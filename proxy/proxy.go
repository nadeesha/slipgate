package proxy

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"sync"

	"github.com/fandango/styr-core/logger"
	"github.com/fandango/styr-core/policy"
	pg_query "github.com/pganalyze/pg_query_go/v6"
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
}

// NewServer creates a new proxy server
func NewServer(listenAddr, destinationURL string, log *logger.Logger) (*Server, error) {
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
	}, nil
}

// Start begins listening for connections
func (s *Server) Start(ctx context.Context) error {
	var err error
	s.listener, err = net.Listen("tcp", s.listenAddr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.listenAddr, err)
	}

	s.logger.Info(fmt.Sprintf("Postgres proxy listening on %s, forwarding to %s:%s", s.listenAddr, s.destinationHost, s.destinationPort))

	go s.acceptLoop(ctx)

	return nil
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

// handleConnection proxies a single client connection
func (s *Server) handleConnection(ctx context.Context, clientConn net.Conn) {
	defer s.wg.Done()
	defer clientConn.Close()

	backendConn, err := net.Dial("tcp", net.JoinHostPort(s.destinationHost, s.destinationPort))
	if err != nil {
		s.logger.Error("Failed to connect to backend", err)
		return
	}
	defer backendConn.Close()

	s.logger.Info(fmt.Sprintf("New connection from %s", clientConn.RemoteAddr()))

	errChan := make(chan error, 2)

	go func() {
		errChan <- s.proxyClientToBackend(ctx, clientConn, backendConn)
	}()

	go func() {
		errChan <- s.proxyBackendToClient(ctx, backendConn, clientConn)
	}()

	select {
	case <-ctx.Done():
		return
	case err := <-errChan:
		if err != nil && err != io.EOF {
			s.logger.Error("Proxy error", err)
		}
	}
}

// proxyClientToBackend forwards messages from client to backend
func (s *Server) proxyClientToBackend(ctx context.Context, clientConn, backendConn net.Conn) error {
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

		if !s.checkPolicy(buf[:n], clientConn) {
			continue
		}

		s.tryLogQuery(buf[:n])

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

// checkPolicy evaluates policy for queries and returns true if allowed
func (s *Server) checkPolicy(data []byte, clientConn net.Conn) bool {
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
				Username: "",
				RoleName: "",
			},
		}

		if !policy.Evaluate(queryCtx) {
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
func (s *Server) tryLogQuery(data []byte) {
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

// extractColumns extracts column names from a SELECT statement
func extractColumns(stmt *pg_query.Node) []string {
	columns := []string{}

	selectStmt := stmt.GetSelectStmt()
	if selectStmt == nil {
		return columns
	}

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
