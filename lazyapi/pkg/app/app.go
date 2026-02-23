package app

import (
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/lazyapi/lazyapi/pkg/commands"
	"github.com/lazyapi/lazyapi/pkg/gui"
)

// App is the main application struct
type App struct {
	Config            *AppConfig
	CollectionManager *collections.Manager
	HTTPClient        *commands.HTTPClient
	Gui               *gui.Gui
}

// NewApp creates a new application instance
func NewApp(config *AppConfig) (*App, error) {
	collectionManager, err := collections.NewManager(config.ConfigDir)
	if err != nil {
		return nil, err
	}

	httpClient := commands.NewHTTPClient(config.UserConfig)

	return &App{
		Config:            config,
		CollectionManager: collectionManager,
		HTTPClient:        httpClient,
	}, nil
}

// Run starts the application
func (self *App) Run() error {
	g, err := gui.NewGui(
		self.Config.UserConfig,
		self.CollectionManager,
		self.HTTPClient,
		self.Config.ConfigDir,
		self.Config.Debug,
	)
	if err != nil {
		return err
	}
	self.Gui = g

	return self.Gui.Run()
}
