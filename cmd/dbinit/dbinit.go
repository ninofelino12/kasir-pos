package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"kasir/internal/db"
)

func main() {
	pg, err := db.GetDB()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Koneksi DB gagal: %v\n", err)
		os.Exit(1)
	}
	defer pg.Close()

	if err := applySchema(pg, "schema_pos.sql"); err != nil {
		fmt.Fprintf(os.Stderr, "Gagal menerapkan schema: %v\n", err)
		os.Exit(1)
	}

	if err := applySeed(pg, "schema_pos.sql"); err != nil {
		fmt.Fprintf(os.Stderr, "Gagal menanam data awal: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Schema dan seed berhasil diterapkan.")
}

// stripInlineComment memotong komentar -- dari baris, menghindari string literal.
func stripInlineComment(line string) string {
	var out strings.Builder
	inString := false
	runes := []rune(line)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		if ch == '\'' {
			if inString {
				// Cek escape: jika karakter sebelumnya adalah backslash, masih dalam string
				if i > 0 && runes[i-1] == '\\' {
					out.WriteRune(ch)
					continue
				}
				inString = false
			} else {
				inString = true
			}
			out.WriteRune(ch)
			continue
		}
		if !inString && ch == '-' && i+1 < len(runes) && runes[i+1] == '-' {
			// Temukan akhir baris setelah --
			return strings.TrimSpace(out.String())
		}
		out.WriteRune(ch)
	}
	return strings.TrimSpace(out.String())
}

func applySchema(pg *sql.DB, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var stmt strings.Builder
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		raw := scanner.Text()
		line := stripInlineComment(raw)
		trimmed := strings.TrimSpace(line)

		// Lewati komentar baris dan baris kosong
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}

		stmt.WriteString(line)
		stmt.WriteString(" ")

		if strings.HasSuffix(trimmed, ";") {
			q := strings.TrimSpace(strings.TrimRight(stmt.String(), " ;"))
			if q == "" {
				stmt.Reset()
				continue
			}
			fmt.Println("Menjalankan:", q)
			if _, err := pg.Exec(q); err != nil {
				return fmt.Errorf("pernyataan SQL gagal: %v\nSQL: %s", err, q)
			}
			stmt.Reset()
		}
	}
	return scanner.Err()
}

func applySeed(pg *sql.DB, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var inSeed bool
	var stmt strings.Builder
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		raw := scanner.Text()
		line := stripInlineComment(raw)
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}

		if strings.Contains(trimmed, "CONTOH DATA AWAL") {
			inSeed = true
			stmt.Reset()
			continue
		}

		if inSeed && strings.HasPrefix(trimmed, "-- ==========================================================") {
			inSeed = false
			stmt.Reset()
			continue
		}

		if !inSeed {
			continue
		}

		stmt.WriteString(line)
		stmt.WriteString(" ")

		if strings.HasSuffix(trimmed, ";") {
			q := strings.TrimSpace(strings.TrimRight(stmt.String(), " ;"))
			if q == "" {
				stmt.Reset()
				continue
			}
			fmt.Println("Menanam:", q)
			if _, err := pg.Exec(q); err != nil {
				return fmt.Errorf("pernyataan seed gagal: %v\nSQL: %s", err, q)
			}
			stmt.Reset()
		}
	}
	return scanner.Err()
}
