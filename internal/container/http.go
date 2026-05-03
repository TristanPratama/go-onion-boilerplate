package container

import (
	httpHandler "go-onion-boilerplate/internal/handler/http"
)

type HTTPContainer struct {
	AuthHandler *httpHandler.AuthHandler
	UserHandler *httpHandler.UserHandler
	// TodoHandler *httpHandler.TodoHandler
}

func newHTTPContainer(infra *InfraContainer, services *ServiceContainer, usecase *UsecaseContainer) *HTTPContainer {
	return &HTTPContainer{
		AuthHandler: httpHandler.NewAuthHandler(usecase.AuthUC, services.Binder, infra.Logger),
		UserHandler: httpHandler.NewUserHandler(usecase.UserUC, services.Binder, infra.Logger),
		// TodoHandler: httpHandler.NewTodoHandler(usecase.TodoUC, services.Binder, infra.Logger),
	}
}
