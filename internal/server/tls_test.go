package server

import "crypto/tls"

func tlsConfig(s *Server) *tls.Config {
	return &tls.Config{Certificates: []tls.Certificate{s.cert}, MinVersion: tls.VersionTLS13}
}
