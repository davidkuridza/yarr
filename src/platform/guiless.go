//go:build !gui

package platform

import (
	"github.com/davidkuridza/yarr/src/server"
)

func Start(s *server.Server) {
	s.Start()
}
