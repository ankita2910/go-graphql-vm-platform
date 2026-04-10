package graph

import (

	"fmt"

	dynamo "vm-platform/graph/internal/dynamo"
	"vm-platform/graph/internal/repository"
)

type Resolver struct {
	Repo *repository.Repo
}

func NewResolver(tableName string) (*Resolver, error) {
	dbClient, err := dynamo.NewClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create DynamoDB client: %w", err)
	}

	return &Resolver{
		Repo: &repository.Repo{
			DB:    dbClient,
			Table: tableName,
		},
	}, nil
}