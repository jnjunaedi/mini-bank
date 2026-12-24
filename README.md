# 🏦 Mini-Bank System

Aplikasi *mini-banking* modular berbasis **Go native** dan **MySQL 8.0** dengan pendekatan **Clean Architecture**. Sistem ini menangani alur finansial inti—seperti *cash deposit*, *withdrawal*, *transfer*, dan *batch salary disbursement*—dengan batas transaksi ACID (`BeginTx`) untuk menjaga konsistensi saldo saat transaksi konkuren. Seluruh lapisan dibangun tanpa *framework* eksternal atau ORM agar kontrol SQL, alokasi memori, dan batas *layer* tetap transparan, serta mengutamakan *value semantics* dan *explicit resource cleanup* untuk menekan *overhead* GC.

---

## 🛠️ Tech Stack

- **Bahasa Utama**: **Go v1.26**
- **HTTP & Routing**: **`net/http`** (Standard Library)
- **Database**: **MySQL 8.0** (ACID)
- **Akses Data**: **`database/sql`** (connection pooling & transaksi raw SQL) & **`go-sql-driver/mysql`**
- **Unit Testing**: **`stretchr/testify`** (`assert`, `mock`)

---

## 🏗️ Arsitektur Sistem

Penerapan **Clean Architecture** memisahkan aturan bisnis dari detail HTTP, validasi *payload*, maupun implementasi *persistence* sehingga setiap lapisan dapat diuji secara terisolasi.

### 1. Struktur Layer Internal

- **Domain / Entity**: Model bisnis inti (`Account`, `Transaction`) dan invariannya; bebas dependensi luar dan mengutamakan *value types*.
- **Use Case / Service**: Orkestrasi alur perbankan (`CashDeposit`, `CashWithdrawal`, `Transfer`, `BatchSalary`) dengan kontrak *interface* (*ports*) ke lapisan *repository*.
- **Repository / Adapter**: Implementasi **`database/sql`** dan **`go-sql-driver/mysql`** untuk transaksi ACID (`BeginTx`), *query* SQL mentah, dan pemetaan baris (`rows.Scan`).
- **Delivery / Infrastructure**: *Handler* **`net/http`** untuk *decoding* JSON, validasi awal, pemanggilan *use case*, dan pemetaan respons.

### 2. Alur Data & Aturan Dependensi

Dependensi selalu mengarah ke dalam (**Dependency Rule**): lapisan inti tidak bergantung pada transport atau infrastruktur luar.

<img src="assets/architecture_flow.png" alt="System Architecture Flow" width="600">

1. **Ingress**: *Handler* `net/http` men-*decode* *request* ke *struct* lokal lalu meneruskan nilai ke *use case*.
2. **Validasi Bisnis**: *Use case* memverifikasi aturan domain dan kredensial/batas transaksi.
3. **Persistence**: *Repository* membuka transaksi ACID via `database/sql`, menjalankan mutasi SQL, dan mengembalikan hasil ke *use case*.

### 3. Prinsip Memori & Keterujian

- **Value Semantics**: Melewatkan *value* (`Account` alih-alih `*Account`) antar batas *layer* bila relevan untuk menjaga alokasi di *stack* dan mengurangi *heap escape*.
- **Mocking via Interface**: *Use case* bergantung pada *interface* sehingga *unit test* dapat menggunakan *mock* `testify` tanpa DB atau jaringan.
- **Deterministic Cleanup**: Menutup *rows* dan *request body* secara eksplisit (`rows.Close()`, `r.Body.Close()`).

---

## 📂 Struktur Proyek

```text
mini-bank/
├── cmd/                # Entry point aplikasi (main.go)
├── config/             # Konfigurasi environment & inisialisasi koneksi MySQL
├── internal/
│   ├── delivery/http/  # Handler & struct request HTTP
│   ├── domain/         # Entitas inti (account.go, transaction.go)
│   ├── repository/     # Implementasi SQL & mock (account.go, transaction.go)
│   └── usecase/        # Orkestrasi bisnis & unit test (*_test.go)
├── migration/          # Skema migrasi SQL
├── pkg/                # Utilitas bersama (security, utils, validator)
├── report/             # Hasil analisis stack & heap (gcflags)
└── worker/             # Pemeliharaan status akun otomatis
```

---

## 🔍 Menjalankan Pengujian

*Unit test* difokuskan pada lapisan *use case* untuk memvalidasi aturan bisnis secara terisolasi:

```bash
go test -v ./internal/usecase/account_test.go
go test -v ./internal/usecase/transaction_test.go
```

---

## 🔌 Spesifikasi API & Contoh Payload

Seluruh *endpoint* berada di `http://localhost:8080/api/v1` dengan `Content-Type: application/json`.

### 1. Registrasi Nasabah & Akun

- **Corporate** — `POST /customer/register`
  ```json
  {
    "customer_type": "CORPORATE",
    "name": "PT Teknologi Maju Bersama",
    "phone_number": "0215556677",
    "email": "info@teknologimaju.co.id",
    "pin": "987654",
    "initial_deposit": 10000000,
    "identity_number": "012345678901234",
    "tax_id": "01.234.567.8-012.000",
    "office_address": "Gedung Cyber Lt. 5, Jl. Kuningan Barat, Jakarta Selatan"
  }
  ```

- **Individual** — `POST /customer/register`
  ```json
  {
    "customer_type": "INDIVIDUAL",
    "name": "John Doe",
    "phone_number": "081234567890",
    "email": "johndoe@email.com",
    "pin": "123456",
    "initial_deposit": 500000,
    "identity_number": "3201234567890001",
    "occupation": "Software Engineer",
    "customer_address": "Jl. Mawar No. 12, Jakarta"
  }
  ```

### 2. Transaksi

- **Cash Deposit** — `POST /transaction/cash-deposit`
  ```json
  {
    "account_number": "1101177966",
    "pin": "654321",
    "amount": 100000,
    "description": "Setoran tunai via ATM"
  }
  ```

- **Cash Withdrawal** — `POST /transaction/cash-withdrawal`
  ```json
  {
    "account_number": "1101177966",
    "pin": "654321",
    "amount": 75000,
    "description": "Tarik tunai ATM"
  }
  ```

- **Peer-to-Peer Transfer** — `POST /transaction/transfer`
  ```json
  {
    "sender_account_number": "1101177966",
    "pin": "654321",
    "receiver_account_number": "1101140357",
    "amount": 50000
  }
  ```

- **Batch Salary Disbursement** — `POST /transaction/batch-salary`
  ```json
  {
    "company_account_number": "1101154997",
    "company_name": "PT Teknologi Maju Bersama",
    "company_pin": "987654",
    "employee_list": [
      {
        "employee_account_number": "1101140357",
        "salary_amount": 2000000
      },
      {
        "employee_account_number": "1101177966",
        "salary_amount": 2000000
      }
    ]
  }
  ```

---

## 🛡️ Business Logic Fail-Safe & Trade-off

1. **Integritas Batch Processing**: Membatasi maksimal **1.000 mutasi per request** dan menerapkan prinsip *all-or-nothing* (*rollback* penuh jika satu entri gagal/tidak valid).
2. **Audit Logika & Transaksi**: Peninjauan rutin pada aturan *use case* serta alur transaksi dan *locking* di *repository* untuk mencegah *partial update* atau kebocoran saldo.
3. **Trade-off**: Memilih *Go native* + *raw SQL* memberi kontrol penuh atas transaksi dan memori, dengan konsekuensi *boilerplate* lebih banyak dibanding ORM serta perlunya disiplin *idempotency* dan *deadlock ordering* saat skala bertambah.

### Ringkasan

Mini-Bank System menunjukkan bahwa **Clean Architecture** dengan **Go native** dan transaksi MySQL yang eksplisit cukup untuk menjaga integritas mutasi keuangan dasar sekaligus memudahkan pengujian unit.
