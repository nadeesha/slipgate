# SSL/TLS Certificates for Demo

This directory contains self-signed SSL certificates for demo purposes.

## Generating Certificates

To generate new self-signed certificates:

```bash
openssl req -x509 -newkey rsa:4096 -keyout server.key -out server.crt -days 365 -nodes -subj "/C=US/ST=Demo/L=Demo/O=Slipgate/CN=localhost"
```

## Files

- `server.crt` - Server certificate
- `server.key` - Private key

## Security Note

⚠️ **These are self-signed certificates for demo/development use only.** 

Do NOT use these certificates in production. For production environments:
1. Obtain certificates from a trusted Certificate Authority (CA)
2. Use proper certificate management practices
3. Rotate certificates regularly
4. Protect private keys with appropriate file permissions

