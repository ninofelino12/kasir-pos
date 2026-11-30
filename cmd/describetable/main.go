package main

import (
	"fmt"
	"os"

	"kasir/internal/db"
)

func main() {
	pg, err := db.GetDB()
	if err != nil {
		fmt.Fprintf(os.Stderr, "koneksi gagal: %v\n", err)
		os.Exit(1)
	}
	defer pg.Close()

	rows, err := pg.Query("SELECT column_name, data_type FROM information_schema.columns WHERE table_name = 'users' ORDER BY ordinal_position")
	if err != nil {
		fmt.Fprintf(os.Stderr, "query gagal: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	fmt.Println("Struktur tabel users:")
	for rows.Next() {
		var colName, dataType string
		if err := rows.Scan(&colName, &dataType); err != nil {
			continue
		}
		fmt.Printf("  %s %s\n", colName, dataType)
	}
}
