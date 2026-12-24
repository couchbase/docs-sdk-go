package main

import (
	"github.com/couchbase/gocb/v2"
)

// #tag::stored-fields-type[]
type Account struct {
	Username  string `json:"username"`
	Email     string `json:"email,omitempty"`
	SessionID string `json:"-"`
}

// #end::stored-fields-type[]

func Example_transcodingFields() {
	opts := gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: "Administrator",
			Password: "password",
		},
	}
	cluster, err := gocb.Connect("localhost", opts)
	if err != nil {
		panic(err)
	}

	bucket := cluster.Bucket("travel-sample")

	collection := bucket.Scope("inventory").Collection("airline")

	// #tag::stored-fields[]
	account := Account{
		Username:  "jsmith",
		Email:     "jsmith@example.com",
		SessionID: "a1b2c3",
	}

	_, err = collection.Upsert("account-jsmith", account, nil)
	if err != nil {
		panic(err)
	}

	// Stored document: {"username":"jsmith","email":"jsmith@example.com"}
	// #end::stored-fields[]

	if err := cluster.Close(nil); err != nil {
		panic(err)
	}
}
