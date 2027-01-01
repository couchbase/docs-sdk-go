package main

import (
	"github.com/couchbase/gocb/v2"
)

func getToken() string {
	return "your-jwt"
}

func Example_connectingJwt() {
	// #tag::jwt-connect[]
	// Replace getToken() with code that gets a token from your identity provider.
	opts := gocb.ClusterOptions{
		Authenticator: &gocb.JWTAuthenticator{
			Token: getToken(),
		},
	}

	cluster, err := gocb.Connect("couchbases://your-ip", opts)
	if err != nil {
		panic(err)
	}
	// #end::jwt-connect[]

	// #tag::jwt-refresh[]
	err = cluster.SetAuthenticator(gocb.SetAuthenticatorOptions{
		Authenticator: &gocb.JWTAuthenticator{
			Token: getToken(),
		},
	})
	if err != nil {
		panic(err)
	}
	// #end::jwt-refresh[]

	err = cluster.Close(nil)
	if err != nil {
		panic(err)
	}
}
