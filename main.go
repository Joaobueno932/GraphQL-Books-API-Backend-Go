package main

import (
	"log"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/handler"
)

func main() {
	bookType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Book",
		Fields: graphql.Fields{
			"id": &graphql.Field{Type: graphql.String},
			"title": &graphql.Field{Type: graphql.String},
			"author": &graphql.Field{Type: graphql.String},
		},
	})

	books := []map[string]string{
		{"id":"1","title":"Clean Code","author":"Robert C. Martin"},
		{"id":"2","title":"The Go Programming Language","author":"Alan A. A. Donovan"},
	}

	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"books": &graphql.Field{
				Type: graphql.NewList(bookType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) { return books, nil },
			},
		},
	})

	schema, _ := graphql.NewSchema(graphql.SchemaConfig{Query: rootQuery})
	h := handler.New(&handler.Config{Schema: &schema, Pretty: true, GraphiQL: true})
	http.Handle("/graphql", h)
	log.Println("GraphQL em :8086 -> /graphql (com GraphiQL)")
	log.Fatal(http.ListenAndServe(":8086", nil))
}
