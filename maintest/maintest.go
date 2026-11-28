package maintest

import (
	"context"
	"errors"
	"os"
	"strings"

	"my-rpc-app/ent"
	"my-rpc-app/storage"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type Testenv struct {
	Storage *storage.NeonStorage
	Client  *ent.Client
}

func GetTestEnv(ctx context.Context) (*Testenv, error) {
	if err := godotenv.Load("../../.env.staging"); err != nil {
		return nil, err;
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL must be set");
	}
	client, err := ent.Open("postgres", databaseURL);
	if err != nil {
		return nil, err;
	}
	if err := client.Schema.Create(ctx); err != nil {
		_ = client.Close()
		return nil, err
	}
	storage, err := storage.NewNeonStorage(ctx)
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	return &Testenv{
		Storage: storage,
		Client:  client,
	}, nil
}