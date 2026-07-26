package restapi

import (
	"encoding/json"
	"epdcallinfo/config"
	"epdcallinfo/datastruct"
	"epdcallinfo/db"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)

			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
			c.Header("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type")
			c.Header("Access-Control-Allow-Credentials", "false")
			c.Set("content-type", "application/json")
		}
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
		}
		c.Next()
	}
}

func InitRestAPI() {
	log.Println("Init Restful API")
	// 创建Gin实例
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	router.Use(Cors())
	// 定义路由
	router.GET("/api/getcallinfo", getCallInfoHandler)
	router.GET("/api/getcallinfobyblankwrapupcode", getCallInfoByBlankWrapupCodeHandler)
	router.GET("/api/getadvancedcallinfo", getAdvancedCallInfoHandler)
	router.GET("/api/getcallinfobycaseid", getCallInfoByCaseIDHandler)
	router.POST("/api/updatecallinfobycaseid", updateCallInfoByCaseIDHandler)
	router.POST("/api/insetcallinfobycallid", insertCallInfoByCaseIDHandler)
	router.POST("/api/updatecallinfobycallid", updateCallInfoByCallIDHandler)
	router.GET("/api/getwrapupcode", getWrapupCodeHandler)
	router.GET("/api/getacdgroup", getAcdGroupHandler)
	router.POST("/api/updatecase", updateCaseHandler)
	router.POST("/api/dissociatecase", dissociateCaseHandler)
	router.GET("/api/test", test)
	router.StaticFile("/", "./hk-epd/index.html")
	router.Static("/hk-epd", "./hk-epd/")

	// 启动HTTP服务
	config := config.GetConfig()
	urlStr := fmt.Sprintf("%s:%s", config.ServerIP, config.RestApiPort)
	go func() {
		log.Println("Start to run http server on : " + urlStr)
		if err := router.Run(urlStr); err != nil {
			log.Fatal(err.Error())
		}
	}()

	urlStrSSL := fmt.Sprintf("%s:%s", config.ServerIP, config.RestApiPortSSL)
	if err := router.RunTLS(urlStrSSL, "cert.pem", "key.pem"); err != nil {
		log.Fatal(err.Error())
	}

}

func test(c *gin.Context) {
	queryParams := c.Query("query")
	var params datastruct.QueryParams
	err := json.Unmarshal([]byte(queryParams), &params)
	if err != nil {
		log.Fatalf("Error unmarshaling JSON: %v", err)
	}
	log.Println(params.DateFrom)

	// Example input from Angular frontend (UTC time format)
	// utcTimeStr := "2025-02-24T13:30:00Z" // Input from frontend

	utcTime, err := time.Parse(time.RFC3339, params.DateFrom)
	if err != nil {
		fmt.Println("Error parsing time:", err)
		return
	}

	loc, _ := time.LoadLocation("Asia/Shanghai") // Set your timezone
	localTime := utcTime.In(loc)

	formattedTime := localTime.Format("2006-01-02 15:04:00")

	fmt.Println("Formatted Local Time:", formattedTime)
}

// getUsersHandler 处理用户请求
func getCallInfoByBlankWrapupCodeHandler(c *gin.Context) {

	callinfo, err := db.GetCallInfoByBlankWrapupCode()

	if err == nil {
		c.JSON(http.StatusOK, callinfo)
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

// getUsersHandler 处理用户请求
func getCallInfoHandler(c *gin.Context) {
	queryParams := c.Query("query")

	var params datastruct.QueryParams
	err := json.Unmarshal([]byte(queryParams), &params)
	if err != nil {
		log.Fatalf("Error unmarshaling JSON: %v", err)
	}

	callinfo, err := db.GetCallInfo(params)

	if err == nil {
		c.JSON(http.StatusOK, callinfo)
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func getWrapupCodeHandler(c *gin.Context) {

	wrapupcodes, err := db.GetWrapupCode()

	if err == nil {
		c.JSON(http.StatusOK, wrapupcodes)
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func getAcdGroupHandler(c *gin.Context) {

	acdgroups, err := db.GetAcdGroup()

	if err == nil {
		c.JSON(http.StatusOK, acdgroups)
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func getAdvancedCallInfoHandler(c *gin.Context) {
	queryParams := c.Query("query")

	var params datastruct.AdvancedQueryParams
	err := json.Unmarshal([]byte(queryParams), &params)
	if err != nil {
		log.Fatalf("Error unmarshaling JSON: %v", err)
	}

	callinfo, err := db.GetAdvCallInfo(params)

	if err == nil {
		c.JSON(http.StatusOK, callinfo)
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func getCallInfoByCaseIDHandler(c *gin.Context) {
	caseID := c.Query("caseID")

	log.Println("Case ID : " + caseID)

	callinfo, err := db.GetCallInfoByCaseID(caseID)

	if err == nil {
		c.JSON(http.StatusOK, callinfo)
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func updateCallInfoByCaseIDHandler(c *gin.Context) {

	var callinfo datastruct.CallInfo
	if err := c.ShouldBindJSON(&callinfo); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	log.Println(callinfo)
	log.Println(callinfo.TelN)
	err := db.UpdateCallInfoByCaseID(callinfo)

	if err == nil {
		c.JSON(http.StatusOK, "Update completed successfully")
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func insertCallInfoByCaseIDHandler(c *gin.Context) {

	var callinfo datastruct.CallInfo
	if err := c.ShouldBindJSON(&callinfo); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	log.Println(callinfo.CallID)
	err := db.InsertCallInfo(callinfo)

	if err == nil {
		c.JSON(http.StatusOK, "Insert completed successfully")
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func updateCallInfoByCallIDHandler(c *gin.Context) {

	var callinfo datastruct.CallInfo
	if err := c.ShouldBindJSON(&callinfo); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	log.Println(callinfo)
	err := db.UpdateCallInfoByCallID(callinfo)

	if err == nil {
		c.JSON(http.StatusOK, "Update completed successfully")
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func updateCaseHandler(c *gin.Context) {

	callid := c.Query("callid")
	caseID := c.Query("caseid")
	title := c.Query("title")
	name := c.Query("name")
	name_cn := c.Query("name_cn")
	tel_d := c.Query("tel_d")
	tel_n := c.Query("tel_n")
	tel_m := c.Query("tel_m")
	fax := c.Query("fax")
	email := c.Query("email")

	log.Printf("Received Request -> callid: %s, caseid: %s, title: %s, name: %s, name_cn: %s, tel_d: %s, tel_n: %s, tel_m: %s, fax: %s, email: %s\n", callid, caseID, title, name, name_cn, tel_d, tel_n, tel_m, fax, email)
	err := db.UpdateCaseID(callid, caseID, title, name, name_cn, tel_d, tel_n, tel_m, fax, email)

	if err == nil {
		c.JSON(http.StatusOK, "Update completed successfully")
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}

func dissociateCaseHandler(c *gin.Context) {

	caseID := c.Query("caseID")

	log.Printf("Received Request ->  case ID: %s\n", caseID)
	err := db.DissociateCase(caseID)

	if err == nil {
		c.JSON(http.StatusOK, "Update completed successfully")
	} else {
		c.JSON(http.StatusOK, err.Error())
	}

}
