package main

import (
	"fmt"
	"sync"
)

var loket sync.Mutex
func main() {
	// Memanggil fungsi transfer untuk tes
	TransferUang("BUDI", "SITI", 40000)
}

func TransferUang(idPengirim string, idPenerima string, jumlah int) {
	loket.Lock()
	defer loket.Unlock()

	fmt.Println("--------------------------------")
	fmt.Printf("Rencana: %s kirim ke %s sebesar Rp%d\n", idPengirim, idPenerima, jumlah)

	// Sekarang fungsi ini sudah "ada" di bawah, jadi nggak merah lagi
	suksesPotong := PotongSaldo(idPengirim, jumlah)
	
	if suksesPotong {
		suksesTambah := TambahSaldo(idPenerima, jumlah)

		if suksesTambah {
			fmt.Println("HASIL: Pesawat Mendarat! Transaksi Selesai.")
		} else {
			RefundSaldo(idPengirim, jumlah)
			fmt.Println("HASIL: Radar Hilang! Saldo dikembalikan (Refund).")
		}
	}
	fmt.Println("--------------------------------")
}

// --- INI ADALAH FUNGSI-FUNGSI PENDUKUNG AGAR TIDAK ERROR ---

func PotongSaldo(id string, nominal int) bool {
	fmt.Printf("[Sistem] Memotong saldo %s sebesar %d...\n", id, nominal)
	return true // Kita anggap selalu sukses dulu untuk latihan
}

func TambahSaldo(id string, nominal int) bool {
	fmt.Printf("[Sistem] Menambah saldo %s sebesar %d...\n", id, nominal)
	return true // Kita anggap selalu sukses dulu
}

func RefundSaldo(id string, nominal int) {
	fmt.Printf("[Sistem] Mengembalikan saldo %s sebesar %d...\n", id, nominal)
}