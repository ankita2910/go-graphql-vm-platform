go-graphql-vm-platform
A GraphQL API built with Go, gqlgen, and AWS DynamoDB for managing VMs and their snapshots.

Tech Stack

Go — backend language
gqlgen — GraphQL server code generation
AWS DynamoDB — database
AWS SDK v2 — DynamoDB client


Architecture
HTTP Request
    ↓
server.go              (entry point — reads env vars, wires dependencies, starts server)
    ↓
graph/generated.go     (gqlgen routing engine — auto-generated, do not edit)
    ↓
schema.resolvers.go    (your resolver functions — business logic lives here)
    ↓
repository/repo.go     (data access layer — talks to DynamoDB)
    ↓
dynamo/client.go       (AWS DynamoDB connection)
    ↓
AWS DynamoDB
Each layer only knows about the layer directly below it.

GraphQL Schema
graphqltype VM {
  id: ID!
  name: String!
  status: String!
  snapshots: [Snapshot!]!
}

type Snapshot {
  id: ID!
  size: Int!
  volume: Volume
}

type Volume {
  id: ID!
  size: Int!
  type: String!
}

type Query {
  vms: [VM!]!
}

How a Query Flows
For the query:
graphqlquery {
  vms {
    id
    snapshots {
      id
      volume { id size type }
    }
  }
}
gqlgen resolves it as a tree:
Query.vms
  → queryResolver.Vms()           returns list of VMs
    → for each VM: VM.snapshots
      → vMResolver.Snapshots()    calls repo.GetSnapshots(ctx, vm.ID)
        → returns snapshots with nested volume
          → volume fields read directly from Snapshot struct (no custom resolver needed)

Environment Variables
VariableRequiredDefaultDescriptionDYNAMODB_TABLE
Yes—DynamoDB table namePORTNo8080HTTP port to listen on

Running Locally
Prerequisites

Go 1.21+
AWS credentials configured (~/.aws/credentials or environment variables)
A DynamoDB table created in AWS

Start the server
bashDYNAMODB_TABLE=your-table-name go run server.go
With a custom port:
bashPORT=9090 DYNAMODB_TABLE=your-table-name go run server.go
Open the GraphQL Playground
Navigate to http://localhost:8080

Code Generation
This project uses gqlgen to generate boilerplate from the schema.
When to re-generate: any time you edit schema.graphqls or gqlgen.yml.
bashgo run github.com/99designs/gqlgen generate
This regenerates:

graph/generated.go — the GraphQL execution engine
graph/model/models_gen.go — Go structs matching your schema types
graph/schema.resolvers.go — resolver stubs (existing implementations are preserved)