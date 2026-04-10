package repository

import (
	"context"
	"log"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"vm-platform/graph/model"
)

type Repo struct {
    DB *dynamodb.Client
    Table string
}

func (r *Repo) GetSnapshots(ctx context.Context, vmID string) ([]*model.Snapshot, error) {
	log.Println("Querying snapshots for VM:", vmID)

	return []*model.Snapshot{
		{
			ID:   "snap-1",
			Size: 10,
			Volume: &model.Volume{
				ID:   "vol-1",
				Size: 100,
				Type: "SSD",
			},
		},
	}, nil
}