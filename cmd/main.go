package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

var gameGrid [][]string


type ipInit struct {
	ip   string
	x  uint
} 

var ipInitStore []ipInit

func init() {
	size := 10
	gameGrid = make([][]string, size)
	for i := range gameGrid {
		gameGrid[i] = make([]string, size)
		for j := range gameGrid[i] {
			zeroBytes := make([]byte, 8)
			gameGrid[i][j] = base64.StdEncoding.EncodeToString(zeroBytes)
		}
	}
}

func intToBase64(n uint64) string {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, n)
	return base64.StdEncoding.EncodeToString(buf)
}

func byteArrayToBitArray(byteArray []byte) []uint8 {
    bitArray := make([]uint8, len(byteArray)*8)
    
    for i, b := range byteArray {
        for j := 0; j < 8; j++ {
            bit := (b >> (7 - j)) & 0x01
            bitArray[i*8 + j] = bit
        }
    }
    
    return bitArray
}

func bitArrayToByteArray(bitArray []uint8) []byte {
    byteArray := make([]byte, (len(bitArray)+7)/8)

    for i, bit := range bitArray {
        if bit != 0 {
            byteArray[i/8] |= (1 << (7 - (i % 8)))
        }
    }

    return byteArray
}

func updateGameGrid(x, y, colorId uint) {

	xSectionOnSavedGrid := x / 4
	ySectionOnSavedGrid := y / 4

	xSubLocation := x % 4
	ySubLocation := y % 4

	savedField := gameGrid[xSectionOnSavedGrid][ySectionOnSavedGrid]

	savedFieldBytes, err := base64.StdEncoding.DecodeString(savedField)
	if err != nil {
		fmt.Println("Error decoding saved field:", err)
		return
	}

	savedFieldBits := byteArrayToBitArray(savedFieldBytes)

	colorBytes, err := base64.StdEncoding.DecodeString(intToBase64(uint64(colorId)))
	if err != nil {
		fmt.Println("Error decoding color bits:", err)
		return
	}

	colorBitsFull := byteArrayToBitArray(colorBytes)
	colorBitsSignificant := colorBitsFull[len(colorBitsFull)-4:]

	for i := range 4 {
		savedFieldBits[ySubLocation*16+xSubLocation*4+uint(i)] = colorBitsSignificant[i]
	}

	newValue := base64.StdEncoding.EncodeToString(bitArrayToByteArray(savedFieldBits))
	gameGrid[xSectionOnSavedGrid][ySectionOnSavedGrid] = newValue
}

func main() {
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


		colorInt, errColor := strconv.ParseUint(color, 10, 64)

		if (errX != nil || errY != nil || errColor != nil) {
			c.JSON(400, gin.H{"error": "x, y, and color must be unsigned integers of 64 bits"})
			return
		}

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

		colorInt, errColor := strconv.ParseUint(color, 10, 64)

		if (errX != nil || errY != nil || errColor != nil) {
			c.JSON(400, gin.H{"error": "x, y, and color must be unsigned integers of 64 bits"})
			return
		}

		encodedItem := intToBase64(colorInt)

		gameGrid[xInt][yInt] = encodedItem

		c.JSON(200, "nice")
	})

	router.GET("/vrchat", func(c *gin.Context){
		c.JSON(200, gameGrid)
	})

	router.GET("/vrchat/init/:x", func(c *gin.Context) {
		
		ip := c.ClientIP()
		fmt.Println("Request IP:", ip)
		
		x := c.Param("x")
		xInt, errX := strconv.ParseUint(x, 10, 64)
		if(errX != nil) {
			c.JSON(400, gin.H{"error": "x must be an unsigned integers"})
			return
		}

		for i := range ipInitStore {
			if ipInitStore[i].ip == ip {
				ipInitStore[i].x = uint(xInt)
				c.Status(200)
				return
			}
		}

		ipInitStore = append(ipInitStore, ipInit{
			ip:  ip,
			x: uint(xInt),
		})

		c.Status(200)
	})

	router.GET("vrchat/complete/:y/:color", func(c *gin.Context) {

		ip := c.ClientIP()
		fmt.Println("Request IP:", ip)
		
		y := c.Param("y")
		color := c.Param("color")

		yInt, errY := strconv.ParseUint(y, 10, 64)

		colorInt, errColor := strconv.ParseUint(color, 10, 64)

		if (errY != nil || errColor != nil) {
			c.JSON(400, gin.H{"error": "y and color must be unsigned integers"})
			return
		}

		var x uint

		found := false
		for i, ipInit := range ipInitStore {
			if ipInit.ip == ip {
				x = ipInit.x
				// Remove the found entry from ipInitStore
				ipInitStore = append(ipInitStore[:i], ipInitStore[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			c.JSON(400, gin.H{"error": "No matching x found for this IP"})
			return
		}

		updateGameGrid(x, uint(yInt), uint(colorInt))

		c.JSON(200, gameGrid)
	})

	router.Run(":8080")
}