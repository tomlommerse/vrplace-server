package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

var gameGrid [][]string = [][]string{
	{"", "", "", "", ""},
	{"", "", "", "", ""},
	{"", "", "", "", ""},
	{"", "", "", "", ""},
	{"", "", "", "", ""},
}

func intToBase64(n uint64) string {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, n)
	return base64.StdEncoding.EncodeToString(buf)
}

func main() {
	fmt.Println("Hello, World!")

	router := gin.Default()

	router.LoadHTMLFiles("views/index.html")
	router.GET("/", func(c *gin.Context) {
		c.File("./views/index.html")
	})

	router.GET("/web/pixels", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"gameGrid": gameGrid,
		})
	})

	router.GET("/web/pixels/:x/:y/:color", func(c *gin.Context) {
		x := c.Param("x")
		y := c.Param("y")
		color := c.Param("color")

		xInt, errX := strconv.ParseUint(x, 10, 64)
		yInt, errY := strconv.ParseUint(y, 10, 64)

		fmt.Println(color)

		colorInt, errColor := strconv.ParseUint(color, 10, 64)
		fmt.Println(colorInt)

		if (errX != nil || errY != nil || errColor != nil) {
			c.JSON(400, gin.H{"error": "x, y, and color must be unsigned integers of 64 bits"})
			return
		}

		fmt.Println(colorInt)
		encodedItem := intToBase64(colorInt)

		gameGrid[xInt][yInt] = encodedItem

		c.JSON(200, gin.H{
			"gameGrid": gameGrid,
		})

	})

	router.GET("/vrchat/:x/:y/:color", func(c *gin.Context){

		x := c.Param("x")
		y := c.Param("y")
		color := c.Param("color")

		xInt, errX := strconv.ParseUint(x, 10, 64)
		yInt, errY := strconv.ParseUint(y, 10, 64)

		fmt.Println(color)

		colorInt, errColor := strconv.ParseUint(color, 10, 64)
		fmt.Println(colorInt)

		if (errX != nil || errY != nil || errColor != nil) {
			c.JSON(400, gin.H{"error": "x, y, and color must be unsigned integers of 64 bits"})
			return
		}

		fmt.Println(colorInt)
		encodedItem := intToBase64(colorInt)

		gameGrid[xInt][yInt] = encodedItem

		c.JSON(200, "nice")
	})

	router.GET("/vrchat", func(c *gin.Context){
		c.JSON(200, gameGrid)
	})

	router.Run(":8080")
}