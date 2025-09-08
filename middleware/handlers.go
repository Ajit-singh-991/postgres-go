package middleware

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"postgres-go/models"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)


type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}


// sendResponse is a helper function to send JSON responses
func sendResponse(w http.ResponseWriter, success bool, message string, data interface{}, err string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := Response{
		Success: success,
		Message: message,
	}
	
	if data != nil {
		response.Data = data
	}
	
	if err != "" {
		response.Error = err
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "    ")
	encoder.Encode(response)
}

func CreateConnection() *sql.DB {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	db, err := sql.Open("postgres", os.Getenv("POSTGRES_URL"))
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatalf("Error pinging the database: %v", err)
	}
	fmt.Println("Successfully connected to the database")

	return db
}


func CreateStock(w http.ResponseWriter, r *http.Request)  {
	var stock models.Stock
	err := json.NewDecoder(r.Body).Decode(&stock)
	if err != nil {
		sendResponse(w, false, "Failed to parse request body", nil, err.Error(), http.StatusBadRequest)
		return
	}
	
	insertID, err := insertStock(stock)
	if err != nil {
		sendResponse(w, false, "Failed to create stock", nil, err.Error(), http.StatusInternalServerError)
		return
	}

	stock.ID = uint(insertID)
	sendResponse(w, true, "Stock created successfully", stock, "", http.StatusCreated)

	
}

func GetStock(w http.ResponseWriter, r *http.Request)  {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		sendResponse(w, false, "Invalid stock ID", nil, "ID must be a number", http.StatusBadRequest)
		return
	}
	
	stock, err := getStockByID(int64(id))
	if err != nil {
		if err.Error() == fmt.Sprintf("no stock found with id %d", id) {
			sendResponse(w, false, "Stock not found", nil, err.Error(), http.StatusNotFound)
			return
		}
		sendResponse(w, false, "Failed to fetch stock", nil, err.Error(), http.StatusInternalServerError)
		return
	}
	
	sendResponse(w, true, "Stock retrieved successfully", stock, "", http.StatusOK)
}

func GetAllStocks(w http.ResponseWriter, r *http.Request)  {
	stocks, err := getAllStocks()
	if err != nil {
		sendResponse(w, false, "Failed to fetch stocks", nil, err.Error(), http.StatusInternalServerError)
		return
	}
	
	sendResponse(w, true, "Stocks retrieved successfully", stocks, "", http.StatusOK)

}

func UpdateStock(w http.ResponseWriter, r *http.Request)  {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		sendResponse(w, false, "Invalid stock ID", nil, "ID must be a number", http.StatusBadRequest)
		return
	}
	
	var stock models.Stock
	err = json.NewDecoder(r.Body).Decode(&stock)
	if err != nil {
		sendResponse(w, false, "Failed to parse request body", nil, err.Error(), http.StatusBadRequest)
		return
	}
	
	err = updateStock(int64(id), stock)
	if err != nil {
		if err.Error() == fmt.Sprintf("no stock found with id %d", id) {
			sendResponse(w, false, "Stock not found", nil, err.Error(), http.StatusNotFound)
			return
		}
		sendResponse(w, false, "Failed to update stock", nil, err.Error(), http.StatusInternalServerError)
		return
	}
	
	// Get the updated stock to return in response
	updatedStock, _ := getStockByID(int64(id))
	sendResponse(w, true, "Stock updated successfully", updatedStock, "", http.StatusOK)

}

func DeleteStock(w http.ResponseWriter, r *http.Request)  {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		sendResponse(w, false, "Invalid stock ID", nil, "ID must be a number", http.StatusBadRequest)
		return
	}
	
	err = deleteStock(int64(id))
	if err != nil {
		if err.Error() == fmt.Sprintf("no stock found with id %d", id) {
			sendResponse(w, false, "Stock not found", nil, err.Error(), http.StatusNotFound)
			return
		}
		sendResponse(w, false, "Failed to delete stock", nil, err.Error(), http.StatusInternalServerError)
		return
	}
	
	sendResponse(w, true, "Stock deleted successfully", nil, "", http.StatusOK)

}


func insertStock(stock models.Stock) (int64, error) {
	db := CreateConnection()
	defer db.Close()

	var lastInsertID int64
	err := db.QueryRow("INSERT INTO stocks(name, company, price) VALUES($1, $2, $3) RETURNING id;",
		stock.Name, stock.Company, stock.Price).Scan(&lastInsertID)
	if err != nil {
		log.Printf("Error inserting new stock: %v", err)
		return 0, err
	}
	fmt.Printf("New stock ID is: %d\n", lastInsertID)
	return lastInsertID, nil
}

func getStockByID(id int64) (models.Stock, error) {
	db := CreateConnection()
	defer db.Close()

	var stock models.Stock
	err := db.QueryRow("SELECT id, created_at, updated_at, name, company, price FROM stocks WHERE id=$1;", id).
		Scan(&stock.ID, &stock.CreatedAt, &stock.UpdatedAt, &stock.Name, &stock.Company, &stock.Price)
	switch err {
	case sql.ErrNoRows:
		return stock, fmt.Errorf("no stock found with id %d", id)
	case nil:
		return stock, nil
	default:
		return stock, err
	}
}

func getAllStocks() ([]models.Stock, error) {
	db := CreateConnection()
	defer db.Close()

	rows, err := db.Query(`
		SELECT id, created_at, updated_at, name, company, price 
		FROM stocks 
		ORDER BY id;`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stocks []models.Stock
	for rows.Next() {
		var stock models.Stock
		err := rows.Scan(
			&stock.ID,
			&stock.CreatedAt,
			&stock.UpdatedAt,
			&stock.Name,
			&stock.Company,
			&stock.Price,
		)
		if err != nil {
			return nil, err
		}
		stocks = append(stocks, stock)
	}
	return stocks, err
}

func updateStock(id int64, stock models.Stock) error {
	db := CreateConnection()
	defer db.Close()

	res, err := db.Exec("UPDATE stocks SET name=$1, company=$2, price=$3 WHERE id=$4;",
		stock.Name, stock.Company, stock.Price, id)
	if err != nil {
		log.Printf("Error updating stock: %v", err)
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return err
	}
	if rowsAffected == 0 {
		log.Printf("No stock found with id %d", id)
		return fmt.Errorf("no stock found with id %d", id)
	}
	return nil
}

func deleteStock(id int64) error {
	db := CreateConnection()
	defer db.Close()

	res, err := db.Exec("DELETE FROM stocks WHERE id=$1;", id)
	if err != nil {
		log.Printf("Error deleting stock: %v", err)
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return err
	}
	if rowsAffected == 0 {
		log.Printf("No stock found with id %d", id)
		return fmt.Errorf("no stock found with id %d", id)
	}
	return nil
}
