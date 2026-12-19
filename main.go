package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"time"
)

type DataProtein struct {
	Spesies string
	DNA     string
	Kelas   int
}

type InfoSekuens struct {
	NomorBaris int    `json:"nomor_baris"`
	Label      string `json:"label"`
}

type HasilBenchmark struct {
	UkuranN       int      `json:"ukuran_n"`
	SekuensA      string   `json:"sekuens_a"`
	SekuensB      string   `json:"sekuens_b"`
	ContohA       []string `json:"contoh_a"`
	ContohB       []string `json:"contoh_b"`
	PanjangLCS    int      `json:"panjang_lcs"`
	KemiripanPers float64  `json:"kemiripan_pers"`
	WaktuIterMs   float64  `json:"waktu_iter_ms"`
	WaktuRekMs    float64  `json:"waktu_rek_ms"`
	RekursifLewat bool     `json:"rekursif_lewat"`
}

const batasAmanRekursif = 15
const maksData = 1200

var dataProtein [maksData]DataProtein
var jumlahData int
var datasetSiap bool

func muatSatuFile(namaFile string, labelSpesies string, batasPerFile int) {
	file, statusBuka := os.Open(namaFile)
	if statusBuka != nil {
		fmt.Println("Gagal membuka file:", namaFile)
		return
	}
	defer file.Close()

	pembaca := bufio.NewReader(file)
	var judul1, judul2, dna string
	var kelas, terisi int
	fmt.Fscan(pembaca, &judul1, &judul2)

	fmt.Fscan(pembaca, &dna, &kelas)
	for dna != "" && terisi < batasPerFile && jumlahData < maksData {
		dataProtein[jumlahData] = DataProtein{Spesies: labelSpesies, DNA: dna, Kelas: kelas}
		jumlahData++
		terisi++
		dna = ""
		kelas = 0
		fmt.Fscan(pembaca, &dna, &kelas)
	}
}

func muatDatasetDNA() {
	datasetSiap = false
	jumlahData = 0

	muatSatuFile("human_data.txt", "Human", 400)
	muatSatuFile("chimp_data.txt", "Chimpanzee", 400)
	muatSatuFile("dog_data.txt", "Dog", 400)

	datasetSiap = jumlahData > 0
	fmt.Println("Dataset siap, total data:", jumlahData)
}

func namaKelasGen(kelas int) string {
	if kelas == 0 {
		return "GPCR"
	} else if kelas == 1 {
		return "Tyrosine kinase"
	} else if kelas == 2 {
		return "Tyrosine phosphatase"
	} else if kelas == 3 {
		return "Synthetase"
	} else if kelas == 4 {
		return "Synthase"
	} else if kelas == 5 {
		return "Ion channel"
	} else if kelas == 6 {
		return "Transcription factor"
	}
	return "Lainnya"
}

func kodonKeAsamAmino(k string) string {
	if k == "TTT" || k == "TTC" {
		return "F"
	} else if k == "TTA" || k == "TTG" || k == "CTT" || k == "CTC" || k == "CTA" || k == "CTG" {
		return "L"
	} else if k == "ATT" || k == "ATC" || k == "ATA" {
		return "I"
	} else if k == "ATG" {
		return "M"
	} else if k == "GTT" || k == "GTC" || k == "GTA" || k == "GTG" {
		return "V"
	} else if k == "TCT" || k == "TCC" || k == "TCA" || k == "TCG" || k == "AGT" || k == "AGC" {
		return "S"
	} else if k == "CCT" || k == "CCC" || k == "CCA" || k == "CCG" {
		return "P"
	} else if k == "ACT" || k == "ACC" || k == "ACA" || k == "ACG" {
		return "T"
	} else if k == "GCT" || k == "GCC" || k == "GCA" || k == "GCG" {
		return "A"
	} else if k == "TAT" || k == "TAC" {
		return "Y"
	} else if k == "TAA" || k == "TAG" || k == "TGA" {
		return "*"
	} else if k == "CAT" || k == "CAC" {
		return "H"
	} else if k == "CAA" || k == "CAG" {
		return "Q"
	} else if k == "AAT" || k == "AAC" {
		return "N"
	} else if k == "AAA" || k == "AAG" {
		return "K"
	} else if k == "GAT" || k == "GAC" {
		return "D"
	} else if k == "GAA" || k == "GAG" {
		return "E"
	} else if k == "TGT" || k == "TGC" {
		return "C"
	} else if k == "TGG" {
		return "W"
	} else if k == "CGT" || k == "CGC" || k == "CGA" || k == "CGG" || k == "AGA" || k == "AGG" {
		return "R"
	} else if k == "GGT" || k == "GGC" || k == "GGA" || k == "GGG" {
		return "G"
	}
	return "X"
}

func translasiDNA(dna string) []string {
	jumlah := len(dna) / 3
	hasil := make([]string, jumlah)
	for i := 0; i < jumlah; i++ {
		awal := i * 3
		hasil[i] = kodonKeAsamAmino(dna[awal : awal+3])
	}
	return hasil
}

func buatDaftarSekuens() []InfoSekuens {
	var daftar [maksData]InfoSekuens
	for i := 0; i < jumlahData; i++ {
		d := dataProtein[i]
		label := fmt.Sprintf("Sekuens #%d (%s | Kelas %d: %s | %d AA)", i+1, d.Spesies, d.Kelas, namaKelasGen(d.Kelas), len(d.DNA)/3)
		daftar[i] = InfoSekuens{NomorBaris: i + 1, Label: label}
	}
	return daftar[:jumlahData]
}

func bentukUrutanProtein(nomorSekuens int, targetN int) ([]string, string, bool) {
	if jumlahData == 0 || targetN <= 0 || targetN > 10000 {
		return nil, "", false
	}

	idxUtama := nomorSekuens - 1
	if idxUtama < 0 || idxUtama >= jumlahData {
		idxUtama = 0
	}

	d := dataProtein[idxUtama]
	pola := translasiDNA(d.DNA)
	if len(pola) == 0 {
		return nil, "", false
	}

	hasilUrutan := make([]string, targetN)
	for i := 0; i < targetN; i++ {
		hasilUrutan[i] = pola[i%len(pola)]
	}

	namaSekuens := fmt.Sprintf("Sekuens #%d (%s)", idxUtama+1, d.Spesies)
	return hasilUrutan, namaSekuens, true
}

func lcsIteratif(a []string, b []string) int {
	n := len(a)
	m := len(b)
	if n > 10000 {
		n = 10000
	}
	if m > 10000 {
		m = 10000
	}
	if n == 0 || m == 0 {
		return 0
	}

	prev := make([]int, m+1)
	curr := make([]int, m+1)

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if a[i-1] == b[j-1] {
				curr[j] = prev[j-1] + 1
			} else if prev[j] > curr[j-1] {
				curr[j] = prev[j]
			} else {
				curr[j] = curr[j-1]
			}
		}
		prev, curr = curr, prev
	}
	return prev[m]
}

func lcsRekursif(a []string, b []string, i int, j int) int {
	if i == 0 || j == 0 {
		return 0
	} else if a[i-1] == b[j-1] {
		return 1 + lcsRekursif(a, b, i-1, j-1)
	} else {
		kiri := lcsRekursif(a, b, i-1, j)
		kanan := lcsRekursif(a, b, i, j-1)
		if kiri > kanan {
			return kiri
		}
		return kanan
	}
}

func hitungSatuUkuran(sekuensA int, sekuensB int, n int, mode string) (HasilBenchmark, bool) {
	urutanA, labelA, okA := bentukUrutanProtein(sekuensA, n)
	urutanB, labelB, okB := bentukUrutanProtein(sekuensB, n)
	if !okA || !okB {
		return HasilBenchmark{}, false
	}

	var panjang int
	var durasiIter float64
	var durasiRek float64
	dilewati := false

	if mode == "iteratif" || mode == "keduanya" {
		ulang := 1
		if n <= 5 {
			ulang = 100000
		} else if n <= 15 {
			ulang = 50000
		} else if n <= 200 {
			ulang = 1000
		}
		mulaiIter := time.Now()
		for k := 0; k < ulang; k++ {
			panjang = lcsIteratif(urutanA, urutanB)
		}
		durasiIter = float64(time.Since(mulaiIter).Nanoseconds()) / 1000000.0 / float64(ulang)
	}

	if mode == "rekursif" || mode == "keduanya" {
		if n <= batasAmanRekursif {
			ulangRek := 1
			if n <= 4 {
				ulangRek = 100000
			} else if n <= 8 {
				ulangRek = 50000
			} else if n <= 11 {
				ulangRek = 1000
			}
			var hasilRek int
			mulaiRek := time.Now()
			for k := 0; k < ulangRek; k++ {
				hasilRek = lcsRekursif(urutanA, urutanB, len(urutanA), len(urutanB))
			}
			durasiRek = float64(time.Since(mulaiRek).Nanoseconds()) / 1000000.0 / float64(ulangRek)
			if mode == "rekursif" {
				panjang = hasilRek
			}
		} else {
			dilewati = true
		}
	}

	kemiripan := 0.0
	if n > 0 && !(mode == "rekursif" && dilewati) {
		kemiripan = (float64(panjang) / float64(n)) * 100.0
	}

	batasCuplikan := n
	if batasCuplikan > 6 {
		batasCuplikan = 6
	}

	fmt.Println("Hitung N =", n, "| LCS =", panjang)

	return HasilBenchmark{
		UkuranN:       n,
		SekuensA:      labelA,
		SekuensB:      labelB,
		ContohA:       urutanA[:batasCuplikan],
		ContohB:       urutanB[:batasCuplikan],
		PanjangLCS:    panjang,
		KemiripanPers: kemiripan,
		WaktuIterMs:   durasiIter,
		WaktuRekMs:    durasiRek,
		RekursifLewat: dilewati,
	}, true
}

func halamanUtama(w http.ResponseWriter, r *http.Request) {
	tmpl, statusTmpl := template.ParseFiles("index.html")
	if statusTmpl != nil {
		http.Error(w, "Template index.html tidak ditemukan", http.StatusInternalServerError)
	} else {
		tmpl.Execute(w, nil)
	}
}

func apiSekuens(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap {
		http.Error(w, "Dataset belum siap", http.StatusInternalServerError)
	} else {
		daftar := buatDaftarSekuens()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(daftar)
	}
}

func apiBenchmark(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap {
		http.Error(w, "Dataset belum siap", http.StatusInternalServerError)
	} else {
		mode := r.URL.Query().Get("mode")
		if mode == "" {
			mode = "keduanya"
		}

		var sekuensA int
		jumlahBacaA, statusA := fmt.Sscan(strings.TrimSpace(r.URL.Query().Get("sekuens_a")), &sekuensA)
		if statusA != nil || jumlahBacaA != 1 || sekuensA <= 0 {
			sekuensA = 2
		}

		var sekuensB int
		jumlahBacaB, statusB := fmt.Sscan(strings.TrimSpace(r.URL.Query().Get("sekuens_b")), &sekuensB)
		if statusB != nil || jumlahBacaB != 1 || sekuensB <= 0 {
			sekuensB = 402
		}

		var daftarN [50]int
		jumlahN := 0

		daftarStr := r.URL.Query().Get("sizes")
		if daftarStr != "" {
			potongan := strings.Split(daftarStr, ",")
			for i := 0; i < len(potongan) && jumlahN < 50; i++ {
				var angka int
				jumlahBaca, statusAngka := fmt.Sscan(strings.TrimSpace(potongan[i]), &angka)
				if statusAngka == nil && jumlahBaca == 1 && angka > 0 {
					daftarN[jumlahN] = angka
					jumlahN++
				}
			}
		} else {
			nStr := r.URL.Query().Get("n")
			var angka int
			jumlahBaca, statusAngka := fmt.Sscan(strings.TrimSpace(nStr), &angka)
			if statusAngka == nil && jumlahBaca == 1 && angka > 0 {
				daftarN[jumlahN] = angka
				jumlahN++
			}
		}

		if jumlahN == 0 {
			daftarN[0] = 1
			daftarN[1] = 2
			daftarN[2] = 3
			jumlahN = 3
		}

		var hasilList [50]HasilBenchmark
		jumlahHasil := 0

		for i := 0; i < jumlahN && jumlahHasil < 50; i++ {
			item, berhasil := hitungSatuUkuran(sekuensA, sekuensB, daftarN[i], mode)
			if berhasil {
				hasilList[jumlahHasil] = item
				jumlahHasil++
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(hasilList[:jumlahHasil])
	}
}

func main() {
	muatDatasetDNA()

	http.HandleFunc("/", halamanUtama)
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, "style.css")
	})
	http.HandleFunc("/api/sekuens", apiSekuens)
	http.HandleFunc("/api/benchmark", apiBenchmark)

	fmt.Println("Server web berjalan di http://localhost:8081")
	statusServer := http.ListenAndServe(":8081", nil)
	if statusServer != nil {
		fmt.Println("Server berhenti:", statusServer)
	}
}
