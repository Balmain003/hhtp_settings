package main

import (
	"fmt"
	"godemo/config"
	auth "godemo/internal/auth"
	"godemo/internal/link"
	"godemo/internal/stat"
	"godemo/internal/user"
	"godemo/pkg/db"
	"godemo/pkg/event"
	"godemo/pkg/middleware"
	"net/http"
)

func App() http.Handler {
	conf := config.LoadConfig()

	db := db.NewDB(conf)

	router := http.NewServeMux()

	eventBus := event.NewEventBus()

	linkRepository := link.NewLinkRepository(db)

	userRepository := user.NewUserRepository(db)

	statRepository := stat.NewStatRepository(db)

	statService := stat.NewStatService(&stat.StatServiceDeps{
		EventBus:       eventBus,
		StatRepository: statRepository,
	})

	authService := auth.NewAuthService(userRepository)
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config:      conf,
		AuthService: authService,
	})
	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepository,
		Config:         conf,
		EventBus:       eventBus,
	})

	stat.NewStatHandler(router, stat.StatHandlerDeps{
		StatRepository: statRepository,
		Config:         conf,
	})

	go statService.AddClick()

	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)
	return stack(router)
}

func main() {
	app := App()
	server := http.Server{
		Addr:    ":8081",
		Handler: app,
	}

	fmt.Println("Server is listening on port 8081")
	server.ListenAndServe()
}
