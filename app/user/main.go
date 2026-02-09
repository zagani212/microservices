package main

import (
	"os"
	"github.com/gin-gonic/gin"
)

type User struct {
	Service	string "`json:service`"
	Users []string "`json:users`"
	Pod	string "`json:pod`"
}

func getUsers(c *gin.Context){
	hostname, err := os.Hostname()
	if err != nil {
		panic(err)
	} 
	names := []string{"alice", "bob", "charlie"}
	users := User{Service: "users", Users: names, Pod: hostname}
	c.JSON(200, users)
}

func main() {
  router := gin.Default()
  router.GET("/users", getUsers)
  router.Run(":8082")
}