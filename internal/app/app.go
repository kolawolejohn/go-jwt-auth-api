package app

import (
	"context"
	"fmt"

	"go_auth/internal/config"
	"go_auth/internal/db"

	"go.uber.org/zap"
)

type App struct {
	Config      config.Config
	MongoClient *db.Mongo
	Redis       *db.Redis
	Logger      *zap.Logger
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

	redisCli, err := db.NewRedis(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &App{
		Config:      cfg,
		MongoClient: mongoCli,
		Redis:       redisCli,
	}, nil
}

func (a *App) Close(ctx context.Context) error {
	if a.MongoClient != nil {
		if err := a.MongoClient.Disconnect(ctx); err != nil {
			return fmt.Errorf("failed to close mongo connection")
		}
	}

	if a.Redis != nil {
		if err := a.Redis.Close(); err != nil {
			return fmt.Errorf("failed to close redis connection")
		}
	}

	return nil
}
