package app

import (
	"context"
	"fmt"

	"go_auth/internal/config"
	"go_auth/internal/db"
)

type App struct {
	Config      config.Config
	MongoClient *db.Mongo
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load()

	if err != nil {
		return nil, err
	}

	mongoCli, err := db.Connect(ctx, cfg)

	if err != nil {
		return nil, err
	}

	return &App{
		Config:      cfg,
		MongoClient: mongoCli,
	}, nil
}

func (a *App) Close(ctx context.Context) error {
	if a.MongoClient == nil {
		return nil
	}

	if err := a.MongoClient.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to close connection")
	}

	return nil
}
