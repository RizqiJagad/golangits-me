# Golang Core Fundamentals & Concurrency for Backend Engineers

Halo Taqiy! Repo ini dirancang khusus untuk membantu kamu menguasai Go Backend secara mendalam dengan pendekatan **Learn by Doing**, **Test-Driven**, dan **Project-Based** dalam waktu 3 hari. 

Sebagai mantan JS/TS, C#, dan PostgreSQL developer, kamu akan belajar dengan membandingkan langsung antara dunia JavaScript/TypeScript dan Go.

## 📅 Kurikulum & Rencana Belajar 3 Hari

| Hari | Topik Utama | Detail Sub-Topik | Target Praktik / Challenge |
| :--- | :--- | :--- | :--- |
| **Hari 1** | **Go Core Fundamentals** | 1.1 Basic Types & Zero Values<br>1.2 Variables & Declarations<br>1.3 Control Structures<br>1.4 Functions & Methods | CLI Statistics Calculator (Mean, Median, Mode) dengan Table-Driven Tests |
| **Hari 2** | **Data Structures, Interfaces & Error Handling** | 2.1 Arrays & Slices<br>2.2 Maps & Concurrency Safety<br>2.3 Structs & Composition<br>2.4 Interfaces (Implicit)<br>2.5 Idiomatic Error Handling | Library CSV Processor (Reader, Filter, Transform) dengan Mock & Interface |
| **Hari 3** | **Concurrency & Mini Project** | 3.1 Goroutines & Channels<br>3.2 Concurrency Patterns (Worker Pool, Context, Mutex)<br>3.3 Backend Architecture (Repo Pattern, DI, Graceful Shutdown)<br>3.4 Mini Project | **Concurrent URL Shortener with Analytics** (PostgreSQL + Redis + Rate Limiting) |

---

## 🛠️ Standar Git & GitHub Professional Workflow

Di industri, kita tidak pernah melakukan push langsung ke branch `main`. Kita selalu menggunakan branch feature dan Pull Request (PR). Berikut adalah alur standar yang akan kamu gunakan selama 3 hari ini:

### 1. Penamaan Branch (Branch Naming Convention)
Gunakan prefix tipe branch diikuti dengan deskripsi singkat:
*   `feat/day1-foundation` -> Untuk pengerjaan materi Hari 1.
*   `feat/day2-data-structures` -> Untuk pengerjaan materi Hari 2.
*   `feat/day3-concurrency` -> Untuk pengerjaan materi Hari 3.

### 2. Standar Commit Message (Conventional Commits)
Gunakan format: `<type>(<scope>): <description>`
*   `feat`: Menambahkan fitur baru atau menyelesaikan challenge.
*   `test`: Menambahkan unit test.
*   `refactor`: Merapikan kode tanpa mengubah perilakunya.
*   `docs`: Menulis dokumentasi/README.

*Contoh:*
*   `feat(day1): implement mean calculation for stats challenge`
*   `test(day1): add table-driven test for median calculation`

### 3. Alur Kerja Praktik Hari Ini:
1.  Buat branch baru dari `main`:
    ```bash
    git checkout -b feat/day1-foundation
    ```
2.  Pelajari materi Hari 1 yang ada di folder `day1/`.
3.  Kerjakan tantangan (Daily Challenge) di `day1/challenge/stats.go`.
4.  Jalankan unit test untuk memastikan semua tes lolos:
    ```bash
    go test ./day1/...
    ```
5.  Commit pekerjaanmu secara berkala:
    ```bash
    git add .
    git commit -m "feat(day1): complete daily challenge skeleton"
    ```
6.  Push ke GitHub:
    ```bash
    git push origin feat/day1-foundation
    ```
7.  Buat Pull Request (PR) ke branch `main` di GitHub dan tag mentor Anda untuk direview!
