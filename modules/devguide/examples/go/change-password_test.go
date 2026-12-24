package main

import (
	"fmt"
	"time"

	"github.com/couchbase/gocb/v2"
)

func Example_changePassword() {
	// tag::change-password[]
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

	// Change the current user's password.
	userMgr := cluster.Users()

	newPassword := "newpassword"
	if err := userMgr.ChangePassword(newPassword, &gocb.ChangePasswordOptions{}); err != nil {
		panic(err)
	}

	// Close the connection that uses the old password
	if err := cluster.Close(nil); err != nil {
		panic(err)
	}

	// Give the new password a moment to apply, then connect again
	time.Sleep(time.Second)
	opts = gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: "Administrator",
			// Use the new password
			Password: newPassword,
		},
	}
	cluster, err = gocb.Connect("localhost", opts)
	if err != nil {
		panic(err)
	}
	fmt.Println("Successfully changed the user's password")

	// Perform an operation with the new connection
	collection := cluster.Bucket("travel-sample").Scope("inventory").Collection("airline")
	_, err = collection.Get("airline_10", nil)
	if err != nil {
		panic(err)
	}
	// end::change-password[]

	resetPasswordToDefault(cluster)
}

// Resets the user's password to its default value, to clear up example changes.
func resetPasswordToDefault(cluster *gocb.Cluster) {
	userMgr := cluster.Users()

	if err := userMgr.ChangePassword("password", &gocb.ChangePasswordOptions{}); err != nil {
		panic(err)
	}

	opts := gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: "Administrator",
			Password: "password",
		},
	}
	_, err := gocb.Connect("localhost", opts)
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully reset password to default value")
}
