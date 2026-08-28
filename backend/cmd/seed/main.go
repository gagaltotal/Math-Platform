// cmd/seed adalah command terpisah (dijalankan sekali lewat `go run
// ./cmd/seed` atau otomatis lewat entrypoint.sh saat container pertama
// kali start) yang membuat akun admin awal dan beberapa course contoh
// untuk CMS. Idempotent: aman dijalankan berkali-kali, tidak akan
// membuat data duplikat.
package main

import (
	"log"

	"mathplatform-backend/internal/config"
	"mathplatform-backend/internal/database"
	"mathplatform-backend/internal/models"
	"mathplatform-backend/internal/utils"

	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("gagal konek ke database: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("gagal migrasi: %v", err)
	}

	seedAdmin(db, cfg)
	seedSampleCourses(db)

	log.Println("seeding selesai")
}

func seedAdmin(db *gorm.DB, cfg *config.Config) {
	if cfg.AdminPassword == "" {
		log.Println("SEED_ADMIN_PASSWORD tidak diset, melewati pembuatan akun admin")
		return
	}

	var count int64
	db.Model(&models.User{}).Where("email = ?", cfg.AdminEmail).Count(&count)
	if count > 0 {
		log.Println("akun admin sudah ada, dilewati")
		return
	}

	hash, err := utils.HashPassword(cfg.AdminPassword)
	if err != nil {
		log.Fatalf("gagal hash password admin: %v", err)
	}

	admin := models.User{
		Name:         cfg.AdminName,
		Email:        cfg.AdminEmail,
		PasswordHash: hash,
		Role:         models.RoleAdmin,
		IsActive:     true,
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("gagal membuat akun admin: %v", err)
	}
	log.Printf("akun admin dibuat: %s", cfg.AdminEmail)
}

func seedSampleCourses(db *gorm.DB) {
	var count int64
	db.Model(&models.Course{}).Count(&count)
	if count > 0 {
		log.Println("course contoh sudah ada, dilewati")
		return
	}

	// ---------- Course 1: Aljabar Dasar (level: dasar) ----------
	course1 := models.Course{
		Title:       "Aljabar Dasar",
		Slug:        "aljabar-dasar",
		Description: "Fondasi aljabar: bilangan, operasi hitung, dan persamaan linear satu variabel — titik awal yang tepat sebelum melangkah ke materi yang lebih tinggi.",
		Level:       models.LevelDasar,
		Published:   true,
		OrderIndex:  1,
	}
	db.Create(&course1)

	mod1 := models.Module{CourseID: course1.ID, Title: "Bilangan dan Operasi Dasar", Slug: "bilangan-dan-operasi-dasar", OrderIndex: 1}
	db.Create(&mod1)

	db.Create(&models.Lesson{
		ModuleID: mod1.ID, Title: "Mengenal Himpunan Bilangan", Slug: "mengenal-himpunan-bilangan",
		OrderIndex: 1, IsFreePreview: true,
		ContentMarkdown: `## Himpunan Bilangan

Sebelum masuk ke aljabar, penting memahami jenis-jenis bilangan yang akan sering kita pakai:

- **Bilangan Asli** ($\mathbb{N}$): $1, 2, 3, 4, \dots$
- **Bilangan Bulat** ($\mathbb{Z}$): $\dots, -2, -1, 0, 1, 2, \dots$
- **Bilangan Rasional** ($\mathbb{Q}$): bisa ditulis sebagai pecahan $\frac{a}{b}$, misalnya $\frac{1}{2}$ atau $0{,}75$
- **Bilangan Real** ($\mathbb{R}$): mencakup semua bilangan rasional dan irasional (seperti $\pi$ dan $\sqrt{2}$)

### Contoh

Manakah dari bilangan berikut yang termasuk bilangan bulat?

$$-5, \quad 3{,}14, \quad 0, \quad \frac{1}{3}, \quad 100$$

Jawaban: $-5$, $0$, dan $100$ adalah bilangan bulat.

> Coba buka **Playground** dan hitung ekspresi sederhana seperti ` + "`sqrt(2)`" + ` untuk melihat nilai desimalnya.`,
	})

	db.Create(&models.Lesson{
		ModuleID: mod1.ID, Title: "Operasi Hitung dan Urutan Operasi", Slug: "operasi-hitung-dan-urutan-operasi",
		OrderIndex: 2, IsFreePreview: false,
		ContentMarkdown: `## Urutan Operasi (PEMDAS)

Saat sebuah ekspresi punya beberapa operator, urutan pengerjaannya adalah:

1. **P**arentheses (tanda kurung)
2. **E**ksponen (pangkat)
3. **M**ultiplication / **D**ivision (perkalian/pembagian, dari kiri ke kanan)
4. **A**ddition / **S**ubtraction (penjumlahan/pengurangan, dari kiri ke kanan)

### Contoh

$$2 + 3 \times 4 = 2 + 12 = 14$$

$$(2 + 3) \times 4 = 5 \times 4 = 20$$

Coba ketik ` + "`2 + 3 * 4`" + ` dan ` + "`(2 + 3) * 4`" + ` di **Playground** untuk memverifikasi sendiri hasilnya.`,
	})

	// ---------- Course 2: Kalkulus Diferensial (level: lanjut) ----------
	course2 := models.Course{
		Title:       "Kalkulus Diferensial",
		Slug:        "kalkulus-diferensial",
		Description: "Memahami konsep limit, turunan, dan penerapannya — dilengkapi playground untuk menghitung turunan numerik secara langsung.",
		Level:       models.LevelLanjut,
		Published:   true,
		OrderIndex:  2,
	}
	db.Create(&course2)

	mod2 := models.Module{CourseID: course2.ID, Title: "Konsep Turunan", Slug: "konsep-turunan", OrderIndex: 1}
	db.Create(&mod2)

	db.Create(&models.Lesson{
		ModuleID: mod2.ID, Title: "Dari Limit ke Turunan", Slug: "dari-limit-ke-turunan",
		OrderIndex: 1, IsFreePreview: true,
		ContentMarkdown: `## Turunan Sebagai Limit

Turunan fungsi $f$ di titik $x$ didefinisikan sebagai:

$$f'(x) = \lim_{h \to 0} \frac{f(x+h) - f(x)}{h}$$

Secara intuitif, ini adalah **kemiringan garis singgung** kurva $f$ di titik $x$.

### Contoh: turunan $f(x) = x^2$

$$f'(x) = \lim_{h \to 0} \frac{(x+h)^2 - x^2}{h} = \lim_{h \to 0} \frac{2xh + h^2}{h} = 2x$$

Jadi $f'(x) = 2x$. Di titik $x = 3$, kemiringannya adalah $6$.

> Buka **Playground → Turunan**, masukkan ekspresi ` + "`x^2`" + ` dan titik ` + "`3`" + `, lalu bandingkan hasil numeriknya dengan perhitungan manual di atas.`,
	})

	// ---------- Course 3: Pemrograman Gaya Mathematica (level: expert) ----------
	course3 := models.Course{
		Title:       "Pemrograman Gaya Mathematica",
		Slug:        "pemrograman-gaya-mathematica",
		Description: "Mengenal gaya notebook & sintaks fungsional ala Wolfram Mathematica, dipraktikkan lewat playground evaluasi ekspresi, turunan, integral, dan plot bawaan platform ini.",
		Level:       models.LevelExpert,
		Published:   true,
		OrderIndex:  3,
	}
	db.Create(&course3)

	mod3 := models.Module{CourseID: course3.ID, Title: "Notebook & Sintaks Dasar", Slug: "notebook-dan-sintaks-dasar", OrderIndex: 1}
	db.Create(&mod3)

	db.Create(&models.Lesson{
		ModuleID: mod3.ID, Title: "Mengenal Notebook: In[] dan Out[]", Slug: "mengenal-notebook-in-out",
		OrderIndex: 1, IsFreePreview: true,
		ContentMarkdown: `## Gaya Notebook

Wolfram Mathematica terkenal dengan antarmuka **notebook**: setiap perintah yang kamu masukkan diberi label ` + "`In[n]:=`" + ` dan hasilnya ditampilkan sebagai ` + "`Out[n]=`" + `. Platform ini meniru gaya tersebut di halaman **Playground**.

### Contoh sesi notebook

` + "```" + `
In[1]:= 2 + 3 * 4
Out[1]= 14

In[2]:= Sqrt[16]
Out[2]= 4

In[3]:= Sin[Pi/2]
Out[3]= 1
` + "```" + `

Di Mathematica asli, fungsi ditulis dengan **huruf kapital di awal** dan **kurung siku** ` + "`[]`" + `, misalnya ` + "`Sqrt[16]`" + ` atau ` + "`Sin[Pi/2]`" + `.

> **Catatan penting:** Playground di platform ini memakai sintaks yang lebih umum (huruf kecil, kurung biasa) seperti ` + "`sqrt(16)`" + ` dan ` + "`sin(pi/2)`" + `, dan mendukung subset aman dari kemampuan Mathematica: evaluasi ekspresi, turunan numerik, integral numerik, dan plot fungsi. Ini BUKAN pengganti penuh Mathematica/Wolfram Language — melainkan sarana latihan konsep sebelum kamu memakai software aslinya.`,
	})

	db.Create(&models.Lesson{
		ModuleID: mod3.ID, Title: "Evaluasi Ekspresi dan Fungsi Bawaan", Slug: "evaluasi-ekspresi-dan-fungsi-bawaan",
		OrderIndex: 2, IsFreePreview: false,
		ContentMarkdown: `## Fungsi Bawaan di Playground

Playground mendukung fungsi-fungsi berikut (tulis dalam huruf kecil):

| Fungsi | Contoh | Keterangan |
|---|---|---|
| ` + "`sqrt(x)`" + ` | ` + "`sqrt(2)`" + ` | Akar kuadrat |
| ` + "`sin, cos, tan`" + ` | ` + "`sin(pi/2)`" + ` | Trigonometri (radian) |
| ` + "`ln(x)`" + ` | ` + "`ln(e)`" + ` | Logaritma natural |
| ` + "`log(x)`" + ` atau ` + "`log(basis, x)`" + ` | ` + "`log(2, 8)`" + ` | Logaritma |
| ` + "`factorial(n)`" + ` | ` + "`factorial(5)`" + ` | $5! = 120$ |
| ` + "`abs, floor, ceil, round`" + ` | ` + "`floor(3.7)`" + ` | Pembulatan |

### Konstanta

- ` + "`pi`" + ` → $\pi \approx 3{,}14159$
- ` + "`e`" + ` → $e \approx 2{,}71828$

### Variabel

Satu variabel bebas didukung: ` + "`x`" + `. Ini dipakai saat kamu ingin **plot grafik** atau menghitung **turunan/integral** terhadap $x$, misalnya ` + "`x^2 - 3*x + 2`" + `.

Coba buka Playground dan eksplorasi sendiri!`,
	})

	db.Create(&models.Lesson{
		ModuleID: mod3.ID, Title: "Analisis Numerik: Turunan dan Integral", Slug: "analisis-numerik-turunan-dan-integral",
		OrderIndex: 3, IsFreePreview: false,
		ContentMarkdown: `## D[] dan Integrate[] ala Mathematica

Di Mathematica asli, turunan simbolik ditulis ` + "`D[f[x], x]`" + ` dan integral ditulis ` + "`Integrate[f[x], x]`" + `. Playground di platform ini menghitung versi **numerik** dari kedua operasi tersebut (bukan hasil simbolik) — cukup untuk eksplorasi dan verifikasi hasil hitungan tangan.

### Turunan numerik

Tab **Turunan** menghitung $f'(x_0)$ memakai metode *central difference*:

$$f'(x_0) \approx \frac{f(x_0+h) - f(x_0-h)}{2h}$$

### Integral numerik

Tab **Integral** menghitung $\int_a^b f(x)\,dx$ memakai **aturan Simpson**, salah satu metode numerik yang akurat untuk fungsi yang halus (smooth).

### Latihan

Hitung $\int_0^{\pi} \sin(x)\,dx$ di Playground (jawaban sebenarnya adalah $2$), lalu bandingkan dengan hasil integral numerik yang kamu dapat.`,
	})

	log.Println("course contoh berhasil dibuat: aljabar-dasar, kalkulus-diferensial, pemrograman-gaya-mathematica")
}
