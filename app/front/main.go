package main

import (
	"os"
	"io/ioutil"
	"encoding/json"
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
)

type User struct {
	Service	string "`json:service`"
	Users []string "`json:users`"
	Pod	string "`json:pod`"
}

type NoteList struct {
	Pod	string "`json:pod`"
	Notes []string "`json:notes`"
}

type Front struct {
	Frontend	string "`json:frontend`"
	Users User "`json:users`"
	Notes NoteList "`json:notes`"
}

func fetchData(url string) []byte {
	client := http.Client{
		Timeout: time.Second * 2, // Timeout after 2 seconds
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		panic(err)
	}

	res, getErr := client.Do(req)
	if getErr != nil {
		panic(getErr)
	}

	if res.Body != nil {
		defer res.Body.Close()
	}

	body, readErr := ioutil.ReadAll(res.Body)
	if readErr != nil {
		panic(readErr)
	}
	return body
}

func getInfos(c *gin.Context){

	body := fetchData(os.Getenv("NOTES_ENDPOINT")+"/notes")
	notes := NoteList{}
	jsonErr := json.Unmarshal(body, &notes)
	if jsonErr != nil {
		panic(jsonErr)
	}

	body = fetchData(os.Getenv("USERS_ENDPOINT")+"/users")
	users := User{}
	jsonErr = json.Unmarshal(body, &users)
	if jsonErr != nil {
		panic(jsonErr)
	}

	front := Front{Frontend: "ok",Users: users,Notes: notes}

	c.JSON(200, front)
}

func main() {
  router := gin.Default()

  router.GET("/", getInfos)
  
  router.Run(":8081")
}