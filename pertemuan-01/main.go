package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Masukkan nama lengkap: ")
	scanner.Scan()
	nama := strings.TrimSpace(scanner.Text())

	fmt.Print("Masukkan jurusan/minat: ")
	scanner.Scan()
	jurusan := strings.TrimSpace(scanner.Text())

	fmt.Print("Target jam belajar per minggu (angka): ")
	scanner.Scan()
	jamTeks := strings.TrimSpace(scanner.Text())

	jam, err := strconv.Atoi(jamTeks)
	if err != nil {
		fmt.Println("Input jam harus berupa angka bulat, misal 6.")
		return
	}

	totalBulan := jam * 4

	fmt.Println("\n=== KARTU PROFIL PESERTA ===")
	fmt.Println("Nama          :", nama)
	fmt.Println("Jurusan       :", jurusan)
	fmt.Printf("Target Belajar: %d jam/minggu (%d jam/bulan)\n", jam, totalBulan)
}
