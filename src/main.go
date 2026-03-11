package main

import (
	"log/slog"
	"github.com/gin-gonic/gin"
	"github.com/oschwald/geoip2-golang/v2"
	"os"
	"os/signal"
	"net/http"
	"net/netip"
	"syscall"
	"strings"
)

var logger *slog.Logger

func main() {

	slog.SetLogLoggerLevel(slog.LevelInfo)
	gin.SetMode(gin.ReleaseMode)

	if (os.Getenv("DEBUG") != "") {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		gin.SetMode(gin.DebugMode)
	} else {
		slog.Info("Starting up Gin server in release mode")
	}
	
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.POST("/checkip",doCheckIPDb)

	go func() {
		if err := router.Run(); err != nil {
			slog.Error("failed to run server", "error",err.Error())
			panic("Can't start server")
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGUSR2)
	<-quit // Block until a signal is received
	slog.Info("Shutting down server...")
	os.Exit(1)

}

type IPCheckReq struct {
	IPAddress    string      `binding:"required" json:"ip_address"`
	Countries    []string    `binding:"required" json:"allowed_countries"`
}

type IPCheckResponse struct {
	IsAllowed    bool        `json:"is_allowed"`
	Country      string      `json:"country"`
	Message      string      `json:"message"`
}


func doCheckIPDb (c *gin.Context) {

	var err error

	var req IPCheckReq

	if err = c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		slog.Error("Error: ",err.Error())
		return
	}

	db, err := geoip2.Open("GeoLite2-Country.mmdb")

	if (err != nil) {
		c.JSON(http.StatusInternalServerError, gin.H{})
		slog.Error("Error Opening Geolite Database ","error",err.Error())
		return
	}

	defer func() {
		// Clean up after the query
		db.Close()
	}()


	response := IPCheckResponse{}
	// By default, do not allow access
	response.IsAllowed = false
	response.Country = ""
	response.Message = "Country not in approved list"
	
	slog.Debug("Checking for record","ipaddress",req.IPAddress)
	ip, err := netip.ParseAddr(req.IPAddress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		slog.Error("Error Parsing IP address ","ipaddress",req.IPAddress,"Error", err.Error())
		return
	}
	
	record, err := db.Country(ip)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		slog.Error("Error checking IP record: ",err.Error())
		return
	}

	if !record.HasData() {
		response.Message = "No data found for IP"
		c.JSON(200, response)
		return
	}



	slog.Debug("IP Country","country",record.Country.ISOCode)
	response.Country = record.Country.ISOCode
	
	// Check to see if the country is found in the array we were sent

	for _, allowed := range req.Countries {
		slog.Debug("Checking","allowedcountry",allowed)
		if strings.EqualFold(allowed,record.Country.ISOCode) {
			response.IsAllowed = true
			response.Message = ""
			slog.Debug("Country is allowed")
			break
		}
	}

	c.JSON(200, response)
	
}
