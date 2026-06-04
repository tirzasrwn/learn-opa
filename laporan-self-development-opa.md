# Laporan Self Development: Open Policy Agent (OPA)

**Nama:** [Isi Nama]
**Tanggal:** [Isi Tanggal]

---

## 1. Pendahuluan

Dalam arsitektur modern yang terdiri dari microservices, Kubernetes, dan CI/CD pipeline, pengelolaan policy secara konsisten menjadi tantangan. Setiap service sering kali memiliki logic authorization sendiri-sendiri, menyebabkan inkonsistensi dan sulit diaudit. Open Policy Agent (OPA) adalah solusi policy-as-code open-source yang memisahkan policy dari application logic. OPA merupakan proyek graduated CNCF yang digunakan oleh perusahaan seperti Goldman Sachs, Bloomberg, Capital One, Atlassian, dan T-Mobile.

Tujuan mempelajari OPA adalah memahami konsep policy-as-code, mampu menulis policy authorization menggunakan bahasa Rego, mampu mengintegrasikan OPA dengan aplikasi Go, serta mampu mengimplementasikan RBAC, ACL, dan validasi input menggunakan Rego.

---

## 2. Konsep Dasar OPA

OPA bekerja sebagai policy decision point, artinya ia hanya memutuskan apakah suatu request diizinkan atau tidak, bukan mengeksekusi keputusan tersebut. Arsitektur OPA terdiri dari tiga komponen utama: input berupa data terstruktur seperti HTTP request atau informasi user, policy yang ditulis dalam bahasa Rego, dan data eksternal seperti daftar roles atau konfigurasi. Ketiganya diproses oleh OPA engine yang menghasilkan decision dalam format JSON.

Terdapat beberapa mode operasi OPA. Mode library mengembed OPA langsung ke dalam aplikasi seperti Go atau Java sehingga latensinya paling rendah. Mode sidecar atau daemon menjalankan OPA sebagai process terpisah di sisi aplikasi. Mode shared service menjalankan OPA sebagai server terpusat yang bisa di-load balance. Proyek yang saya kerjakan menggunakan mode library Go, di mana OPA terintegrasi langsung dalam proses aplikasi tanpa overhead network call.

---

## 3. Bahasa Rego

Rego adalah declarative query language yang terinspirasi dari Datalog, dirancang khusus untuk evaluasi policy. Rego menggunakan pendekatan deklaratif di mana kita mendefinisikan apa yang diinginkan, bukan bagaimana cara mendapatkannya. Struktur dasarnya terdiri dari package, default value, dan rules. Setiap rule akan bernilai true jika seluruh kondisi di dalamnya terpenuhi. Jika ada beberapa rule dengan nama yang sama, maka rule tersebut bersifat OR — cukup satu rule yang terpenuhi maka hasilnya true.

Dalam proyek ini saya menulis tiga policy. Pertama, ACL policy yang mengatur akses berdasarkan method HTTP dan atribut user. GET diizinkan untuk semua orang, POST hanya untuk admin, dan DELETE hanya untuk admin dari departemen IT. Policy ini menunjukkan bagaimana incremental rules bekerja di Rego — tiga rule dengan nama `allow` yang dievaluasi secara OR.

Kedua, RBAC policy yang menggunakan data eksternal berupa daftar roles dalam format JSON. Policy ini mengecek apakah seorang user memiliki permission tertentu berdasarkan role yang dimilikinya. Data roles berisi tiga role: admin dengan permission read, write, dan delete; viewer hanya dengan permission read; dan editor dengan permission read dan write. Pendekatan ini memisahkan data dari policy, sehingga perubahan role dan permission cukup dilakukan di file JSON tanpa mengubah kode aplikasi atau policy.

Ketiga, validation policy untuk memvalidasi input user. Policy ini mengecek bahwa username tidak boleh kosong, email tidak boleh kosong dan harus mengandung karakter @, serta age harus berada di antara 18 hingga 120. Validasi semacam ini biasanya ditulis di dalam kode aplikasi, namun dengan OPA validasi dapat dipusatkan dan lebih mudah diaudit.

Rego juga menyediakan framework testing bawaan. Kita dapat menulis file test yang menguji policy dengan berbagai skenario input, lalu menjalankannya dengan perintah `opa test ./policies`. Ini memungkinkan policy diuji secara terisolasi sebelum digunakan di production.

---

## 4. Use Case Implementasi

Proyek ini mengimplementasikan OPA untuk authorization API menggunakan Go library. Pola integrasinya adalah membuat prepared query dari policy yang sudah ditulis, kemudian mengevaluasi setiap request dengan memanggil method Eval. Karena OPA berjalan dalam proses yang sama dengan aplikasi, tidak ada latency tambahan dari network call.

Use case pertama adalah API authorization sederhana. Policy mengecek method HTTP dan atribut user untuk menentukan apakah request diizinkan. Ini bisa dikembangkan untuk skenario yang lebih kompleks seperti rate limiting, validasi parameter, atau otorisasi berbasis resource.

Use case kedua adalah RBAC. Dengan memisahkan data roles ke file JSON terpisah, perubahan struktur organisasi atau permission cukup dilakukan dengan mengupdate data tanpa mengubah kode. Ini sangat berguna di organisasi dengan struktur role yang kompleks dan sering berubah.

Use case ketiga adalah validasi input. Policy memvalidasi field-field seperti username, email, dan age secara terpusat. Pendekatan ini memastikan konsistensi validasi di seluruh service dan memudahkan audit ketika ada perubahan aturan validasi.

Use case keempat adalah complex query, di mana OPA digunakan untuk memfilter dan mentransformasi data. Contohnya adalah mencari user yang aktif dan berusia di atas 18 tahun dari sekumpulan data user. Ini menunjukkan bahwa OPA tidak hanya untuk sekadar allow/deny, tetapi juga bisa digunakan untuk mengambil keputusan yang lebih kompleks.

---

## 5. Hands-On

Proyek ini memiliki struktur direktori sebagai berikut. Direktori utama berisi file main.go sebagai entry point aplikasi Go, file go.mod dan go.sum untuk dependency management, direktori policies yang berisi tiga file Rego yaitu acl.rego, rbac.rego, dan validation.rego, direktori data yang berisi roles.json untuk data RBAC, serta direktori examples yang kosong dan siap digunakan untuk eksperimen.

Program menjalankan enam demo secara berurutan. Demo pertama adalah basic evaluation menggunakan policy inline yang mengecek apakah method request adalah GET. Hasilnya, method GET menghasilkan true sedangkan POST menghasilkan false.

Demo kedua adalah RBAC. User alice dengan role admin memiliki akses ke permission write sehingga hasilnya true. User charlie dengan role viewer hanya memiliki permission read sehingga ketika mencoba akses write hasilnya false.

Demo ketiga adalah ACL dengan lima skenario pengujian. GET selalu diizinkan meskipun user bukan admin. POST ditolak untuk non-admin tetapi diizinkan untuk admin. DELETE hanya diizinkan untuk admin dari departemen IT, sementara admin dari departemen HR ditolak.

Demo keempat adalah validasi input dengan empat skenario. Input valid dengan username john, email john@example.com, dan age 25 menghasilkan true. Username kosong menghasilkan false. Email tanpa karakter @ menghasilkan false. Age di bawah 18 juga menghasilkan false.

Demo kelima menunjukkan data binding di mana policy membaca greeting dari data konfigurasi yang di-pass dari Go. Hasilnya menampilkan pesan "Welcome to OPA!" yang diambil dari data eksternal.

Demo keenam adalah complex query yang memfilter user dengan age di atas atau sama dengan 18 dan status active true. Dari empat user, hanya Alice dan Diana yang memenuhi kriteria.

Untuk menjalankan proyek ini, cukup jalankan perintah `go run main.go` dari direktori learn-opa.

---

## 6. Pembelajaran dan Tantangan

Beberapa hal baru yang saya pelajari dari proyek ini. Pertama, konsep policy-as-code di mana policy dipisah dari kode aplikasi sehingga lebih mudah diaudit dan diubah tanpa perlu redeploy. Kedua, pendekatan deklaratif Rego yang fokus pada apa yang diinginkan bukan bagaimana cara mendapatkannya. Ketiga, praktik default deny sebagai best practice keamanan di mana semua request ditolak secara default kecuali ada rule yang secara eksplisit mengizinkan. Keempat, incremental rules di mana multiple rule dengan nama yang sama bersifat OR. Kelima, implicit iteration menggunakan syntax seperti `data.roles[_]` tanpa perlu menulis loop for secara eksplisit.

Tantangan utama yang saya hadapi adalah perbedaan mental model Rego dengan bahasa imperatif pada umumnya. Rego tidak memiliki konsep for loop, if-else, atau return statement seperti di Go atau Python. Butuh waktu untuk membiasakan diri dengan pendekatan deklaratif dan pattern matching. Tantangan lainnya adalah debugging policy yang membutuhkan tools seperti `opa eval` untuk evaluasi cepat dan `opa trace --explain=full` untuk melihat langkah-langkah evaluasi secara detail. Menentukan granularitas policy juga menjadi tantangan — sejauh mana policy harus detail dan kapan logic sebaiknya tetap di kode aplikasi.

Sumber belajar yang saya gunakan antara lain Rego Playground untuk eksperimen cepat, dokumentasi resmi OPA, dan VS Code Extension OPA dari Styra yang menyediakan live diagnostics dan formatting.

---

## 7. Kesimpulan

OPA memberikan pendekatan modern untuk policy management yang terpusat, konsisten, dan auditable. Sebagai graduated CNCF project, OPA memiliki ekosistem yang matang dengan integrasi ke berbagai platform. Melalui proyek ini, saya berhasil menulis policy authorization menggunakan Rego untuk skenario ACL, RBAC, dan validasi input, mengintegrasikan OPA sebagai library Go untuk evaluasi in-process, memahami pola default deny dan incremental rules, serta mengimplementasikan enam skenario policy yang berbeda.

Rencana selanjutnya adalah mempelajari OPA sebagai standalone service dengan REST API, Gatekeeper untuk Kubernetes admission control, Conftest untuk validasi Infrastructure as Code, dan OPAL untuk real-time policy update. Dengan menguasai OPA, saya dapat menerapkan policy-as-code di organisasi, mengurangi duplikasi logic authorization, dan meningkatkan auditability serta compliance sistem secara keseluruhan.

---

> *Laporan ini dibuat sebagai dokumentasi pembelajaran mandiri (self development) mengenai Open Policy Agent dan bahasa Rego, berdasarkan proyek praktik di learn-opa.*
