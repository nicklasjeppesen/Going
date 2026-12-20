package container

import (
	"myapp/internal/app/contracts"
	"myapp/internal/app/infrastructure"

	customrouter "github.com/nicklasjeppesen/going_internal/super/customrouter"
)

// GetContainer binds the interfaces in contracts to their implementations.
// Controllers and hubs ask for them in their Loader. Register interfaces only,
// never models or concrete structs.
func GetContainer() *customrouter.Container {

	container := customrouter.NewContainer()

	container.Register(func() contracts.Logger { return new(infrastructure.StdLogger) })

	return container

}
