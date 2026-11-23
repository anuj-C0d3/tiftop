package maintest

import (
	"context"
	"os"

	"my-rpc-app/ent"
	"my-rpc-app/storage"

	"github.com/joho/godotenv"
)

type Testenv struct {
	Storage *storage.NeonStorage
	Client  *ent.Client
}

func GetTestEnv(ctx context.Context) (*Testenv, error) {
	if err := godotenv.Load("../../.env.staging"); err != nil {
		return nil, err;
	}
	client, err := ent.Open("postgres", os.Getenv("DATABASE_URL"));
	if err != nil {
		return nil, err;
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