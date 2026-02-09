package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type User struct {
	Login    string `json:"login"`
	Name     string `json:"name"`
	NumRepos int    `json:"public_repos"`
}

func userInfo(login string) (*User, error) {
	// make API call to github to get user info
	/* Call the github api for a given login
	e,g https://api.github.com/users/lichess4
	and return a User struct
	*/

	var client http.Client

	res, err := client.Get(fmt.Sprintf("https://api.github.com/users/%s", login))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: %s", res.Status)
	}
	// obtiene el contenido de la respuesta y lo decodifica en un struct User
	var user User
	err = json.NewDecoder(res.Body).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil

}

func main() {
	user, err := userInfo("lichess4")
	if err != nil {
		log.Fatalf("Error getting user info: %v", err)
	}
	fmt.Printf("%v\n", user)
}
