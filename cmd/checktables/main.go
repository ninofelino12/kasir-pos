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

	rows, err := pg.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name")
	if err != nil {
		fmt.Fprintf(os.Stderr, "query gagal: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	fmt.Println("Tabel yang ada di public:")
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		fmt.Println(" -", name)
	}
}
