// main.go
package main

import (
	"epdcallinfo/config"
	"epdcallinfo/db"
	"epdcallinfo/restapi"
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

var (
	once sync.Once
)

func main() {
	config := config.LoadConfig()
	fmt.Println(fmt.Sprintf("Config: %+v", config))

	once.Do(db.InitializeDB)
	defer db.Close()

	restapi.InitRestAPI()

	select {}

}

func test(c *gin.Context) {
	fmt.Println("Text")
	c.JSON(http.StatusOK, "")
}
