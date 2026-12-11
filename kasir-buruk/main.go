// Kode ini sengaja ditulis buruk untuk latihan pertemuan 4.
// Jangan dijadikan contoh. Tugas Anda: temukan masalahnya, lalu perbaiki.
package main

import "fmt"

type Kantin struct {
	Nama   []string
	Harga  []int
	Stok   []int
	Kas    int
	Member bool
}

func (k *Kantin) Proses(menu string, jumlah int, metode string, uang int) int {
	idx := -1
	for i := 0; i < len(k.Nama); i++ {
		if k.Nama[i] == menu {
			idx = i
		}
	}
	if idx == -1 {
		fmt.Println("menu tidak ada")
		return 0
	}
	if k.Stok[idx] < jumlah {
		fmt.Println("stok kurang")
		return 0
	}
	k.Stok[idx] = k.Stok[idx] - jumlah
	total := k.Harga[idx] * jumlah
	if k.Member == true {
		total = total - total*10/100
	}
	if metode == "tunai" {
		if uang < total {
			fmt.Println("uang kurang")
			return 0
		}
		k.Kas = k.Kas + total
		fmt.Println("lunas tunai", menu, jumlah, "total", total, "kembali", uang-total)
		return uang - total
	} else if metode == "qris" {
		if uang < total {
			fmt.Println("saldo kurang")
			return 0
		}
		k.Kas = k.Kas + total
		fmt.Println("lunas qris", menu, jumlah, "total", total)
		return 0
	}
	fmt.Println("metode tidak dikenal")
	return 0
}

func main() {
	k := &Kantin{
		Nama:  []string{"Nasi goreng", "Es teh"},
		Harga: []int{15000, 5000},
		Stok:  []int{3, 10},
	}

	k.Proses("Nasi goreng", 2, "tunai", 50000)
	k.Proses("Nasi goreng", 1, "tunai", 10000)
	k.Proses("Es teh", -4, "qris", 0)
	k.Proses("Es teh", 1, "kartu", 5000)
	k.Stok[1] = -99

	fmt.Println("stok:", k.Stok, "kas:", k.Kas)
}
