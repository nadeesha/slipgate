package proxy

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"sync"

	"github.com/fandango/slipgate-core/config"
	"github.com/fandango/slipgate-core/logger"
	"github.com/fandango/slipgate-core/policy"
	"github.com/fandango/slipgate-core/ratelimit"
	pg_query "github.com/pganalyze/pg_query_go/v6"
	"golang.org/x/crypto/bcrypt"
)

// Server represents a Postgres proxy server
type Server struct {
	listenAddr      string
	destinationURL  string
	listener        net.Listener
	wg              sync.WaitGroup
	shutdownChan    chan struct{}
	destinationHost string
	destinationPort string
	logger          *logger.Logger
	config          *config.Config
	rateLimiter     *ratelimit.Limiter
}

// connContext holds per-connection state including authenticated user info
type connContext struct {
	username string
	group    string
}

// NewServer creates a new proxy server
func NewServer(listenAddr, destinationURL string, log *logger.Logger, cfg *config.Config) (*Server, error) {
	u, err := url.Parse(destinationURL)
	if err != nil {
		return nil, fmt.Errorf("invalid destination URL: %w", err)
	}

	host := u.Hostname()
	port := u.Port()
	if port == "" {
		port = "5432"
	}

	return &Server{
		listenAddr:      listenAddr,
		destinationURL:  destinationURL,
		destinationHost: host,
		destinationPort: port,
		shutdownChan:    make(chan struct{}),
		logger:          log,
		config:          cfg,
		rateLimiter:     ratelimit.New(),
	}, nil
}

// Start begins listening for connections
func (s *Server) Start(ctx context.Context) error {
	var err error

	// Check if TLS is enabled
	if s.config.Postgres.TLS.Enabled {
		// Load TLS certificate and key
		cert, err := tls.LoadX509KeyPair(s.config.Postgres.TLS.CertFile, s.config.Postgres.TLS.KeyFile)
		if err != nil {
			return fmt.Errorf("failed to load TLS certificate: %w", err)
		}

		// Configure TLS
		tlsConfig := &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}

		// Create TLS listener
		s.listener, err = tls.Listen("tcp", s.listenAddr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to listen on %s with TLS: %w", s.listenAddr, err)
		}

		s.logger.Info(fmt.Sprintf("Postgres proxy listening on %s (TLS enabled), forwarding to %s:%s", s.listenAddr, s.destinationHost, s.destinationPort))
	} else {
		// Create regular TCP listener
		s.listener, err = net.Listen("tcp", s.listenAddr)
		if err != nil {
			return fmt.Errorf("failed to listen on %s: %w", s.listenAddr, err)
		}

		s.logger.Info(fmt.Sprintf("Postgres proxy listening on %s, forwarding to %s:%s", s.listenAddr, s.destinationHost, s.destinationPort))
	}

	go s.acceptLoop(ctx)

	return nil
}

// readStartupMessage reads and parses the PostgreSQL startup message
func readStartupMessage(conn net.Conn) (map[string]string, error) {
	// Read length (4 bytes)
	lenBuf := make([]byte, 4)
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		return nil, fmt.Errorf("failed to read startup message length: %w", err)
	}
	length := binary.BigEndian.Uint32(lenBuf)

	// Read the rest of the message
	msgBuf := make([]byte, length-4)
	if _, err := io.ReadFull(conn, msgBuf); err != nil {
		return nil, fmt.Errorf("failed to read startup message body: %w", err)
	}

	// Parse protocol version (first 4 bytes of message body)
	if len(msgBuf) < 4 {
		return nil, fmt.Errorf("startup message too short")
	}

	params := make(map[string]string)
	params["protocol_version"] = fmt.Sprintf("%d", binary.BigEndian.Uint32(msgBuf[0:4]))

	// Parse key-value pairs (null-terminated strings)
	offset := 4
	for offset < len(msgBuf)-1 {
		// Read key
		keyEnd := offset
		for keyEnd < len(msgBuf) && msgBuf[keyEnd] != 0 {
			keyEnd++
		}
		if keyEnd >= len(msgBuf) {
			break
		}
		key := string(msgBuf[offset:keyEnd])
		offset = keyEnd + 1

		// Read value
		valueEnd := offset
		for valueEnd < len(msgBuf) && msgBuf[valueEnd] != 0 {
			valueEnd++
		}
		if valueEnd >= len(msgBuf) {
			break
		}
		value := string(msgBuf[offset:valueEnd])
		offset = valueEnd + 1

		if key != "" {
			params[key] = value
		}
	}

	return params, nil
}

// readPasswordMessage reads the password from a PasswordMessage
func readPasswordMessage(conn net.Conn) (string, error) {
	// Read message type (should be 'p')
	typeBuf := make([]byte, 1)
	if _, err := io.ReadFull(conn, typeBuf); err != nil {
		return "", fmt.Errorf("failed to read password message type: %w", err)
	}
	if typeBuf[0] != 'p' {
		return "", fmt.Errorf("expected password message ('p'), got '%c'", typeBuf[0])
	}

	// Read length
	lenBuf := make([]byte, 4)
	if _, err := io.ReadFull(conn, lenBuf); err != nil {
		return "", fmt.Errorf("failed to read password message length: %w", err)
	}
	length := binary.BigEndian.Uint32(lenBuf)

	// Read password (null-terminated string)
	passBuf := make([]byte, length-4)
	if _, err := io.ReadFull(conn, passBuf); err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}

	// Remove null terminator
	if len(passBuf) > 0 && passBuf[len(passBuf)-1] == 0 {
		passBuf = passBuf[:len(passBuf)-1]
	}

	return string(passBuf), nil
}

// sendAuthRequest sends an authentication request to the client (cleartext password)
func sendAuthRequest(conn net.Conn) error {
	// AuthenticationCleartextPassword message: 'R' + length(8) + type(3)
	msg := make([]byte, 9)
	msg[0] = 'R'
	binary.BigEndian.PutUint32(msg[1:5], 8) // length includes itself (4 bytes) + auth type (4 bytes)
	binary.BigEndian.PutUint32(msg[5:9], 3) // auth type 3 = cleartext password

	_, err := conn.Write(msg)
	return err
}

// sendAuthOk sends authentication success message to the client
func sendAuthOk(conn net.Conn) error {
	// AuthenticationOk message: 'R' + length(8) + type(0)
	msg := make([]byte, 9)
	msg[0] = 'R'
	binary.BigEndian.PutUint32(msg[1:5], 8)
	binary.BigEndian.PutUint32(msg[5:9], 0) // auth type 0 = success

	_, err := conn.Write(msg)
	return err
}

// sendAuthError sends an authentication error message to the client
func sendAuthError(conn net.Conn, message string) error {
	return sendPostgresError(conn, message)
}

// buildStartupMessage creates a startup message with given parameters
func buildStartupMessage(params map[string]string) []byte {
	// Calculate message size
	size := 4 + 4 // length + protocol version
	for k, v := range params {
		if k != "protocol_version" {
			size += len(k) + 1 + len(v) + 1 // key + null + value + null
		}
	}
	size++ // final null terminator

	msg := make([]byte, size)
	offset := 0

	// Write length
	binary.BigEndian.PutUint32(msg[offset:offset+4], uint32(size))
	offset += 4

	// Write protocol version
	protocolVersion := uint32(196608) // 3.0
	if pv, ok := params["protocol_version"]; ok {
		fmt.Sscanf(pv, "%d", &protocolVersion)
	}
	binary.BigEndian.PutUint32(msg[offset:offset+4], protocolVersion)
	offset += 4

	// Write key-value pairs
	for k, v := range params {
		if k != "protocol_version" {
			copy(msg[offset:], k)
			offset += len(k)
			msg[offset] = 0
			offset++
			copy(msg[offset:], v)
			offset += len(v)
			msg[offset] = 0
			offset++
		}
	}

	// Final null terminator
	msg[offset] = 0

	return msg
}

// acceptLoop handles incoming connections
func (s *Server) acceptLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.shutdownChan:
			return
		default:
			conn, err := s.listener.Accept()
			if err != nil {
				select {
				case <-s.shutdownChan:
					return
				default:
					s.logger.Error("Error accepting connection", err)
					continue
				}
			}

			s.wg.Add(1)
			go s.handleConnection(ctx, conn)
		}
	}
}

// handleConnection proxies a single client connection with authentication
func (s *Server) handleConnection(ctx context.Context, clientConn net.Conn) {
	defer s.wg.Done()
	defer clientConn.Close()

	s.logger.Info(fmt.Sprintf("New connection from %s", clientConn.RemoteAddr()))

	s.logger.Info(fmt.Sprintf("[%s] Reading startup message from client", clientConn.RemoteAddr()))
	startupParams, err := readStartupMessage(clientConn)
	if err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to read startup message", clientConn.RemoteAddr()), err)
		return
	}

	s.logger.Info(fmt.Sprintf("[%s] Startup message received - protocol_version: %s, user: %s, database: %s",
		clientConn.RemoteAddr(),
		startupParams["protocol_version"],
		startupParams["user"],
		startupParams["database"]))
	for k, v := range startupParams {
		if k != "protocol_version" && k != "user" && k != "database" {
			s.logger.Info(fmt.Sprintf("[%s] Startup param: %s = %s", clientConn.RemoteAddr(), k, v))
		}
	}

	username := startupParams["user"]
	if username == "" {
		s.logger.Error(fmt.Sprintf("[%s] No username in startup message", clientConn.RemoteAddr()), nil)
		sendAuthError(clientConn, "No username provided")
		return
	}

	s.logger.Info(fmt.Sprintf("[%s] Requesting cleartext password authentication for user: %s", clientConn.RemoteAddr(), username))
	if err := sendAuthRequest(clientConn); err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to send auth request", clientConn.RemoteAddr()), err)
		return
	}

	s.logger.Info(fmt.Sprintf("[%s] Waiting for password message", clientConn.RemoteAddr()))
	password, err := readPasswordMessage(clientConn)
	if err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to read password message", clientConn.RemoteAddr()), err)
		return
	}
	s.logger.Info(fmt.Sprintf("[%s] Password message received", clientConn.RemoteAddr()))

	s.logger.Info(fmt.Sprintf("[%s] Looking up user: %s", clientConn.RemoteAddr(), username))
	user, exists := s.config.GetUser(username)
	if !exists {
		s.logger.Warn(fmt.Sprintf("[%s] Authentication failed: user '%s' not found", clientConn.RemoteAddr(), username))
		sendAuthError(clientConn, fmt.Sprintf("Authentication failed for user '%s'", username))
		return
	}
	s.logger.Info(fmt.Sprintf("[%s] User found: %s, role: %s", clientConn.RemoteAddr(), username, user.Role))

	s.logger.Info(fmt.Sprintf("[%s] Validating password for user: %s", clientConn.RemoteAddr(), username))
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordBcrypt), []byte(password)); err != nil {
		s.logger.Warn(fmt.Sprintf("[%s] Authentication failed: invalid password for user '%s'", clientConn.RemoteAddr(), username))
		sendAuthError(clientConn, fmt.Sprintf("Authentication failed for user '%s'", username))
		return
	}
	s.logger.Info(fmt.Sprintf("[%s] Password validation successful for user: %s", clientConn.RemoteAddr(), username))

	connCtx := &connContext{
		username: username,
		group:    user.Role,
	}
	s.logger.Info(fmt.Sprintf("[%s] Authentication successful - user: %s, role: %s", clientConn.RemoteAddr(), username, user.Role))

	s.logger.Info(fmt.Sprintf("[%s] Connecting to backend: %s:%s", clientConn.RemoteAddr(), s.destinationHost, s.destinationPort))
	backendConn, err := net.Dial("tcp", net.JoinHostPort(s.destinationHost, s.destinationPort))
	if err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to connect to backend", clientConn.RemoteAddr()), err)
		sendAuthError(clientConn, "Internal server error")
		return
	}
	defer backendConn.Close()
	s.logger.Info(fmt.Sprintf("[%s] Backend connection established", clientConn.RemoteAddr()))

	destURL, err := url.Parse(s.destinationURL)
	if err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to parse destination URL", clientConn.RemoteAddr()), err)
		sendAuthError(clientConn, "Internal server error")
		return
	}

	serviceUser := destURL.User.Username()
	if serviceUser == "" {
		serviceUser = "postgres"
	}
	s.logger.Info(fmt.Sprintf("[%s] Using service account: %s for backend connection", clientConn.RemoteAddr(), serviceUser))

	backendParams := make(map[string]string)
	for k, v := range startupParams {
		backendParams[k] = v
	}
	backendParams["user"] = serviceUser
	backendStartupMsg := buildStartupMessage(backendParams)

	s.logger.Info(fmt.Sprintf("[%s] Sending startup message to backend with user: %s", clientConn.RemoteAddr(), serviceUser))
	if _, err := backendConn.Write(backendStartupMsg); err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to send startup to backend", clientConn.RemoteAddr()), err)
		sendAuthError(clientConn, "Internal server error")
		return
	}

	s.logger.Info(fmt.Sprintf("[%s] Performing backend authentication", clientConn.RemoteAddr()))
	if err := s.authenticateBackend(backendConn, destURL); err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Backend authentication failed", clientConn.RemoteAddr()), err)
		sendAuthError(clientConn, "Internal server error")
		return
	}
	s.logger.Info(fmt.Sprintf("[%s] Backend authentication completed successfully", clientConn.RemoteAddr()))

	s.logger.Info(fmt.Sprintf("[%s] Sending AuthenticationOk to client", clientConn.RemoteAddr()))
	if err := sendAuthOk(clientConn); err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to send AuthenticationOk", clientConn.RemoteAddr()), err)
		return
	}

	s.logger.Info(fmt.Sprintf("[%s] Forwarding backend ready messages to client", clientConn.RemoteAddr()))
	if err := s.forwardBackendReady(backendConn, clientConn); err != nil {
		s.logger.Error(fmt.Sprintf("[%s] Failed to forward backend ready", clientConn.RemoteAddr()), err)
		return
	}

	s.logger.Info(fmt.Sprintf("[%s] Connection established, entering proxy mode", clientConn.RemoteAddr()))

	errChan := make(chan error, 2)

	go func() {
		errChan <- s.proxyClientToBackend(ctx, clientConn, backendConn, connCtx)
	}()

	go func() {
		errChan <- s.proxyBackendToClient(ctx, backendConn, clientConn)
	}()

	select {
	case <-ctx.Done():
		s.logger.Info(fmt.Sprintf("[%s] Connection closed due to context cancellation", clientConn.RemoteAddr()))
		return
	case err := <-errChan:
		if err != nil && err != io.EOF {
			s.logger.Error(fmt.Sprintf("[%s] Proxy error", clientConn.RemoteAddr()), err)
		} else {
			s.logger.Info(fmt.Sprintf("[%s] Connection closed normally", clientConn.RemoteAddr()))
		}
	}
}

// authenticateBackend handles the backend authentication process
func (s *Server) authenticateBackend(backendConn net.Conn, destURL *url.URL) error {
	password, _ := destURL.User.Password()

	for {
		// Read message type
		typeBuf := make([]byte, 1)
		if _, err := io.ReadFull(backendConn, typeBuf); err != nil {
			return fmt.Errorf("failed to read backend message type: %w", err)
		}
		msgType := typeBuf[0]

		s.logger.Info(fmt.Sprintf("Backend message type: %c (%d)", msgType, msgType))

		lenBuf := make([]byte, 4)
		if _, err := io.ReadFull(backendConn, lenBuf); err != nil {
			return fmt.Errorf("failed to read backend message length: %w", err)
		}
		length := binary.BigEndian.Uint32(lenBuf)

		// Read message body
		bodyBuf := make([]byte, length-4)
		if _, err := io.ReadFull(backendConn, bodyBuf); err != nil {
			return fmt.Errorf("failed to read backend message body: %w", err)
		}

		switch msgType {
		case 'R':
			if len(bodyBuf) >= 4 {
				authType := binary.BigEndian.Uint32(bodyBuf[0:4])
				s.logger.Info(fmt.Sprintf("Backend auth type: %d", authType))

				switch authType {
				case 0:
					s.logger.Info("Backend authentication successful")
					return nil
				case 3:
					s.logger.Info("Backend requesting cleartext password")
					passMsg := make([]byte, 1+4+len(password)+1)
					passMsg[0] = 'p'
					binary.BigEndian.PutUint32(passMsg[1:5], uint32(4+len(password)+1))
					copy(passMsg[5:], password)
					passMsg[len(passMsg)-1] = 0
					if _, err := backendConn.Write(passMsg); err != nil {
						return fmt.Errorf("failed to send password to backend: %w", err)
					}
					s.logger.Info("Sent password to backend")
				case 5:
					s.logger.Info("Backend requesting MD5 password (not implemented)")
					return fmt.Errorf("MD5 authentication not supported")
				case 10:
					s.logger.Info("Backend requesting SASL authentication")
					return fmt.Errorf("SASL authentication not supported - please configure PostgreSQL to use 'password' authentication method (set 'password_encryption = md5' or use trust/password auth in pg_hba.conf)")
				default:
					return fmt.Errorf("unsupported backend auth type: %d", authType)
				}
			}
		case 'E':
			errMsg := string(bodyBuf)
			s.logger.Error("Backend authentication error", fmt.Errorf("%s", errMsg))
			return fmt.Errorf("backend authentication failed: %s", errMsg)
		default:
			s.logger.Warn(fmt.Sprintf("Unexpected message type during backend auth: %c", msgType))
		}
	}
}

// forwardBackendReady forwards backend ready messages to the client
func (s *Server) forwardBackendReady(backendConn, clientConn net.Conn) error {
	for {
		typeBuf := make([]byte, 1)
		if _, err := io.ReadFull(backendConn, typeBuf); err != nil {
			return fmt.Errorf("failed to read backend ready message type: %w", err)
		}
		msgType := typeBuf[0]

		lenBuf := make([]byte, 4)
		if _, err := io.ReadFull(backendConn, lenBuf); err != nil {
			return fmt.Errorf("failed to read backend ready message length: %w", err)
		}
		length := binary.BigEndian.Uint32(lenBuf)

		// Read message body
		bodyBuf := make([]byte, length-4)
		if _, err := io.ReadFull(backendConn, bodyBuf); err != nil {
			return fmt.Errorf("failed to read backend ready message body: %w", err)
		}

		msg := make([]byte, 1+4+len(bodyBuf))
		msg[0] = msgType
		binary.BigEndian.PutUint32(msg[1:5], length)
		copy(msg[5:], bodyBuf)

		if _, err := clientConn.Write(msg); err != nil {
			return fmt.Errorf("failed to forward message to client: %w", err)
		}

		s.logger.Info(fmt.Sprintf("Forwarded backend message type: %c", msgType))

		if msgType == 'Z' {
			s.logger.Info("Backend ready for queries")
			return nil
		}
	}
}

// proxyClientToBackend forwards messages from client to backend
func (s *Server) proxyClientToBackend(ctx context.Context, clientConn, backendConn net.Conn, connCtx *connContext) error {
	buf := make([]byte, 8192)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, err := clientConn.Read(buf)
		if err != nil {
			return err
		}

		if !s.checkRateLimit(buf[:n], clientConn, connCtx) {
			continue
		}

		if !s.checkPolicy(buf[:n], clientConn, connCtx) {
			continue
		}

		s.tryLogQuery(buf[:n], connCtx)

		if _, err := backendConn.Write(buf[:n]); err != nil {
			return err
		}
	}
}

// proxyBackendToClient forwards messages from backend to client
func (s *Server) proxyBackendToClient(ctx context.Context, backendConn, clientConn net.Conn) error {
	buf := make([]byte, 8192)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, err := backendConn.Read(buf)
		if err != nil {
			return err
		}

		if _, err := clientConn.Write(buf[:n]); err != nil {
			return err
		}
	}
}

func (s *Server) checkRateLimit(data []byte, clientConn net.Conn, connCtx *connContext) bool {
	if len(data) < 5 || data[0] != 'Q' {
		return true
	}

	groupConfig, groupExists := s.config.Policy.Groups[connCtx.group]
	if !groupExists {
		return true
	}

	if !s.rateLimiter.Allow(connCtx.username, groupConfig.RateLimitPerMinute) {
		errMsg := fmt.Sprintf("Rate limit exceeded: %d queries per minute allowed for role '%s'",
			groupConfig.RateLimitPerMinute, connCtx.group)
		if err := sendPostgresError(clientConn, errMsg); err != nil {
			s.logger.Error("Failed to send rate limit error to client", err)
		}
		s.logger.Warn(fmt.Sprintf("[%s] Rate limit exceeded for user '%s' (role: %s, limit: %d/min)",
			clientConn.RemoteAddr(), connCtx.username, connCtx.group, groupConfig.RateLimitPerMinute))
		return false
	}

	return true
}

// checkPolicy evaluates policy for queries and returns true if allowed
func (s *Server) checkPolicy(data []byte, clientConn net.Conn, connCtx *connContext) bool {
	if len(data) < 5 || data[0] != 'Q' {
		return true
	}

	query := string(data[5:])
	if idx := strings.IndexByte(query, 0); idx >= 0 {
		query = query[:idx]
	}

	result, err := pg_query.Parse(query)
	if err != nil {
		return true
	}

	if len(result.Stmts) > 0 {
		stmt := result.Stmts[0].Stmt
		queryCtx := &policy.QueryContext{
			Query:         query,
			StatementType: getStatementType(stmt),
			Tables:        extractTables(stmt),
			Columns:       extractColumns(stmt),
			Statement:     stmt,
			User: &policy.UserContext{
				Username: connCtx.username,
				Group:    connCtx.group,
			},
		}

		if !policy.Evaluate(queryCtx, &s.config.Policy) {
			errMsg := fmt.Sprintf("Policy denied access to query on table(s): %s",
				strings.Join(queryCtx.Tables, ", "))
			if err := sendPostgresError(clientConn, errMsg); err != nil {
				s.logger.Error("Failed to send policy error to client", err)
			}
			s.logger.Warn(fmt.Sprintf("Policy denied query: %s", query))
			return false
		}
	}

	return true
}

// tryLogQuery attempts to parse and log queries from the data stream
func (s *Server) tryLogQuery(data []byte, connCtx *connContext) {
	if len(data) < 5 {
		return
	}

	if data[0] == 'Q' {
		if len(data) > 5 {
			query := string(data[5:])
			if idx := strings.IndexByte(query, 0); idx >= 0 {
				query = query[:idx]
			}

			result, err := pg_query.Parse(query)
			if err != nil {
				s.logger.Warn(fmt.Sprintf("Query parse error: %s | error: %v", query, err))
				return
			}

			fingerprint, err := pg_query.Fingerprint(query)
			if err != nil {
				fingerprint = "unknown"
			}

			logEntry := map[string]interface{}{
				"query":       query,
				"fingerprint": fingerprint,
				"statements":  len(result.Stmts),
				"username":    connCtx.username,
				"role":        connCtx.group,
			}

			if len(result.Stmts) > 0 {
				stmt := result.Stmts[0].Stmt
				logEntry["type"] = getStatementType(stmt)

				tables := extractTables(stmt)
				if len(tables) > 0 {
					logEntry["tables"] = tables
				}
			}

			s.logger.Query(logEntry)
		}
	}
}

// getStatementType returns the type of SQL statement
func getStatementType(stmt *pg_query.Node) string {
	switch {
	case stmt.GetSelectStmt() != nil:
		return "SELECT"
	case stmt.GetInsertStmt() != nil:
		return "INSERT"
	case stmt.GetUpdateStmt() != nil:
		return "UPDATE"
	case stmt.GetDeleteStmt() != nil:
		return "DELETE"
	case stmt.GetCreateStmt() != nil:
		return "CREATE TABLE"
	case stmt.GetDropStmt() != nil:
		return "DROP"
	case stmt.GetAlterTableStmt() != nil:
		return "ALTER TABLE"
	case stmt.GetTransactionStmt() != nil:
		return "TRANSACTION"
	default:
		return "OTHER"
	}
}

// extractTables extracts table names from a statement
func extractTables(stmt *pg_query.Node) []string {
	tables := []string{}

	if selectStmt := stmt.GetSelectStmt(); selectStmt != nil {
		for _, from := range selectStmt.FromClause {
			if rangeVar := from.GetRangeVar(); rangeVar != nil {
				if rangeVar.Relname != "" {
					tables = append(tables, rangeVar.Relname)
				}
			}
		}
	}

	if insertStmt := stmt.GetInsertStmt(); insertStmt != nil {
		if relation := insertStmt.Relation; relation != nil {
			if relation.Relname != "" {
				tables = append(tables, relation.Relname)
			}
		}
	}

	if updateStmt := stmt.GetUpdateStmt(); updateStmt != nil {
		if relation := updateStmt.Relation; relation != nil {
			if relation.Relname != "" {
				tables = append(tables, relation.Relname)
			}
		}
	}

	if deleteStmt := stmt.GetDeleteStmt(); deleteStmt != nil {
		if relation := deleteStmt.Relation; relation != nil {
			if relation.Relname != "" {
				tables = append(tables, relation.Relname)
			}
		}
	}

	return tables
}

// extractColumns extracts column names from a statement (SELECT, INSERT, UPDATE, DELETE)
func extractColumns(stmt *pg_query.Node) []string {
	columns := []string{}

	// Handle SELECT statements
	if selectStmt := stmt.GetSelectStmt(); selectStmt != nil {
		for _, target := range selectStmt.TargetList {
			resTarget := target.GetResTarget()
			if resTarget == nil {
				continue
			}

			if resTarget.Name != "" {
				columns = append(columns, resTarget.Name)
				continue
			}

			if resTarget.Val == nil {
				continue
			}

			if columnRef := resTarget.Val.GetColumnRef(); columnRef != nil {
				var columnName string
				for _, field := range columnRef.Fields {
					if strNode := field.GetString_(); strNode != nil {
						if strNode.Sval == "*" {
							columns = append(columns, "*")
							columnName = ""
							break
						} else {
							columnName = strNode.Sval
						}
					}
					if aStar := field.GetAStar(); aStar != nil {
						columns = append(columns, "*")
						columnName = ""
						break
					}
				}
				if columnName != "" {
					columns = append(columns, columnName)
				}
			}
		}
		return columns
	}

	// Handle INSERT statements
	if insertStmt := stmt.GetInsertStmt(); insertStmt != nil {
		if insertStmt.Cols != nil {
			for _, col := range insertStmt.Cols {
				if resTarget := col.GetResTarget(); resTarget != nil {
					if resTarget.Name != "" {
						columns = append(columns, resTarget.Name)
					}
				}
			}
		}
		if len(columns) == 0 {
			columns = []string{"*"}
		}
		return columns
	}

	if updateStmt := stmt.GetUpdateStmt(); updateStmt != nil {
		for _, target := range updateStmt.TargetList {
			if resTarget := target.GetResTarget(); resTarget != nil {
				if resTarget.Name != "" {
					columns = append(columns, resTarget.Name)
				}
			}
		}
		return columns
	}

	if deleteStmt := stmt.GetDeleteStmt(); deleteStmt != nil {
		return []string{"*"}
	}

	return columns
}

// sendPostgresError sends a PostgreSQL protocol error message to the client
func sendPostgresError(conn net.Conn, message string) error {
	severity := "ERROR"
	sqlstate := "42501"

	messageContent := fmt.Sprintf("S%s\x00C%s\x00M%s\x00\x00", severity, sqlstate, message)
	messageLength := len(messageContent) + 4

	response := make([]byte, 1+4+len(messageContent))
	response[0] = 'E'
	binary.BigEndian.PutUint32(response[1:5], uint32(messageLength))
	copy(response[5:], messageContent)

	_, err := conn.Write(response)
	return err
}

// Shutdown gracefully stops the server
func (s *Server) Shutdown(ctx context.Context) error {
	close(s.shutdownChan)

	if s.listener != nil {
		s.listener.Close()
	}

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
