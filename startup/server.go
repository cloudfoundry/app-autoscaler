package startup

import (
	"fmt"

	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/helpers/auth"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/models"
	"code.cloudfoundry.org/lager/v3"
	"github.com/cloudfoundry-community/go-cfenv"
	"github.com/tedsuo/ifrit"
	"github.com/tedsuo/ifrit/grouper"
)

// ServerBuilder helps build servers with consistent error handling
type ServerBuilder struct {
	Name       string
	CreateFunc func() (ifrit.Runner, error)
}

// CreateServers creates multiple servers with standardized error handling
func CreateServers(builders []ServerBuilder, logger lager.Logger) grouper.Members {
	var members grouper.Members
	for _, builder := range builders {
		server, err := builder.CreateFunc()
		ExitOnError(err, logger, fmt.Sprintf("failed to create %s", builder.Name))
		members = append(members, grouper.Member{Name: builder.Name, Runner: server})
	}
	return members
}

// Server creates a ServerBuilder with the given name and creation function
func Server(name string, createFunc func() (ifrit.Runner, error)) ServerBuilder {
	return ServerBuilder{
		Name:       name,
		CreateFunc: createFunc,
	}
}

// ApplicationServer selects a listener before constructing its routes. CF uses
// the runtime PORT listener; local integration uses the native-mTLS listener.
func ApplicationServer(native, cf ServerBuilder) ServerBuilder {
	if cfenv.IsRunningOnCF() {
		return cf
	}
	return native
}

// XFCCServer initializes authentication only when the selected CF listener is built.
func XFCCServer(name string, logger lager.Logger, config models.XFCCAuth, createFunc func(auth.XFCCAuthMiddleware) (ifrit.Runner, error)) ServerBuilder {
	return Server(name, func() (ifrit.Runner, error) {
		middleware, err := auth.NewXfccAuthMiddleware(logger, config)
		if err != nil {
			return nil, err
		}
		return createFunc(middleware)
	})
}

// StartService is a convenience function that creates servers and starts them
func StartService(logger lager.Logger, servers ...ServerBuilder) {
	members := CreateServers(servers, logger)
	err := StartServices(logger, members)
	if err != nil {
		ExitOnError(err, logger, "service startup failed")
	}
}
