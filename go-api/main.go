package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/golang-jwt/jwt/v5"
	"gonum.org/v1/gonum/mat"
)

func main() {
	app := fiber.New()
	app.Use(cors.New())

	app.Post("/process", func(c *fiber.Ctx) error {
		var input [][]float64
		if err := c.BodyParser(&input); err != nil {
			return err
		}

		rows := len(input)
		cols := len(input[0])

		data := []float64{}
		for _, row := range input {
			data = append(data, row...)
		}

		A := mat.NewDense(rows, cols, data)

		var qr mat.QR
		qr.Factorize(A)

		var Q mat.Dense
		var R mat.Dense

		qr.QTo(&Q)
		qr.RTo(&R)

		qData := matrixToSlice(&Q)
		rData := matrixToSlice(&R)

		result := map[string]interface{}{
			"Q": qData,
			"R": rData,
		}

		jsonData, _ := json.Marshal(result)

		token, err := generateToken()
		if err != nil {
			return err
		}

		req, err := http.NewRequest("POST", "http://node-api:3000/stats", bytes.NewBuffer(jsonData))
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		var response map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&response)

		return c.JSON(response)
	})

	app.Listen(":4000")
}

func matrixToSlice(m *mat.Dense) [][]float64 {
	r, c := m.Dims()
	result := make([][]float64, r)
	for i := range result {
		result[i] = make([]float64, c)
		for j := 0; j < c; j++ {
			result[i][j] = m.At(i, j)
		}
	}
	return result
}

func generateToken() (string, error) {
	secret := []byte("supersecreto")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"service": "go-api",
		"exp":     time.Now().Add(time.Hour).Unix(),
	})

	return token.SignedString(secret)
}