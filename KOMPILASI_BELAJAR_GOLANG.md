# 🚀 Petualangan Lengkap Belajar Golang Dasar — Kompilasi Materi

*Cerita dari zero sampai hero dalam memahami dasar-dasar Go*

---

## Prolog: Kenapa Golang?

Golang itu kayak kopi pagi — simpel, cepet, dan bikin produktif. Dibuat sama Google karena mereka capek sama bahasa yang ribet. Jadi Go itu: **simple syntax, fast compile, built for concurrency**. Gas mulai!

---

## 📖 Bab 1: "Hello World" — Pertemuan Pertama

Setiap perjalanan dimulai dari satu langkah. Di Go, langkah itu adalah:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello World")
}
```

**Yang perlu lu paham:**
- `package main` → Ini program yang bisa di-run, bukan library
- `import "fmt"` → Import package buat nge-print
- `func main()` → Titik masuk program. Tanpa ini, gak jalan
- `fmt.Println()` → Print ke console + newline

**Jalankan:** `go run helloworld.go`

Congrats! Lu udah nulis program Go pertama lu. 🎉

---

## 📖 Bab 2: Komentar — Catatan buat Diri Sendiri

Komentar itu kayak sticky note di kode. Compiler nge-ignore ini, tapi lu (dan temen satu tim) bakal butuh.

```go
// Single line comment - buat penjelasan singkat

/*
Multiline comment
Bisa buat penjelasan panjang
Atau dokumentasi
*/
```

**Pro tip:** Jangan over-comment hal yang obvious. Comment yang explain *kenapa*, bukan *apa*.

---

## 📖 Bab 3: Variable — Tempat Nyimpen Data

Variable itu kayak kotak penyimpanan. Ada beberapa cara ngedeclare:

```go
// Cara 1: Short declaration (paling sering dipake)
name := "Asrofil"
age := 23

// Cara 2: Explicit
var name string = "Mohammad"
var age int8 = 23

// Cara 3: Bulk declaration
var (
    firstName = "Mohammad"
    middleName = "Asrofil"
    lastName = "Nadib"
)
```

**Kunci:**
- `:=` cuma bisa di dalam function (local)
- `var` bisa di mana aja
- Nama variable harus dipake — Go gak suka yang nganggur

---

## 📖 Bab 4: Constant — Nilai yang Gak Boleh Berubah

Constant itu variable yang dikunci. Sekali di-set, permanen.

```go
const (
    firstName string = "Mohammad"
    lastname         = "Nadib"  // type inferred
)
```

**Kapan dipake?** Nilai fixed kayak PI, config, atau enum-style values.

---

## 📖 Bab 5: Tipe Data Dasar — Arsenal Lu

### Number
```go
fmt.Println(1)      // int
fmt.Println(3.5)    // float
// Ada int8, int16, int32, int64 — tergantung kebutuhan
```

### String
```go
name := "Mohammad Asrofil Nadib"
len(name)      // panjang string
name[0]        // byte pertama (return uint8)
string(name[0]) // konversi ke string
```

### Boolean
```go
benar := true
salah := false
```

**Mindset:** Go itu **strict typing**. Type harus jelas. Gak ada "dynamic" kayak JS.

---

## 📖 Bab 6: Operator — Matematika & Perbandingan

### Matematika
```go
c := a + b - d*e   // +, -, *, /
i += 10            // i = i + 10
j++                // j = j + 1
j--                // j = j - 1
```

### Perbandingan
```go
isLulus := absensi > lulusAbsensi  // >, <, >=, <=, ==, !=
```

### Boolean Logic
```go
lulus := lulusNilai && lulusAbsensi  // AND
// Ada juga || (OR) dan ! (NOT)
```

---

## 📖 Bab 7: Type Declaration & Conversion — Custom Types

### Type Alias
Bikin "nickname" buat type biar lebih meaningful:

```go
type NoKTP string

var ktpAsrofil NoKTP = "1234567890"
var contoh string = "222222222"
var contohKtp NoKTP = NoKTP(contoh)  // conversion
```

### Type Conversion
Go gak auto-convert. Lu harus explicit:

```go
var nilai32 int32 = 32768
var nilai64 int64 = int64(nilai32)
var nilai16 int16 = int16(nilai32)  // hati-hati overflow!

// String <-> byte
var e uint8 = name[0]
var eString = string(e)
```

**Inget:** `int` ke `int32` itu beda type. Conversion wajib!

---

## 📖 Bab 8: Array — List dengan Ukuran Tetap

Array di Go itu **fixed size**. Deklarasi = ukuran udah pasti.

```go
var names [3]string
names[0] = "Mohammad"
names[1] = "Asrofil"
names[2] = "Nadib"

// Atau inline
var values = [3]int{90, 80, 70}

// Auto-size
var lagi = [...]int{10, 20, 30, 40, 50}
fmt.Println(len(lagi))  // 5
```

**Kekurangan:** Size fixed = kurang fleksibel. Makanya...

---

## 📖 Bab 9: Slice — Array yang Fleksibel

Slice itu **reference** ke array. Bisa grow, bisa shrink. Ini yang paling sering dipake!

```go
var months = [...]string{"Januari", "Februari", ..., "Desember"}

slice1 := months[10:]           // dari index 10 sampai akhir
slice1[0] = "Bulan Baru"       // ubah data — months ikut berubah!

// Append — nambah elemen
slice2 := append(slice1, "wawawa")

// Make — bikin slice dari awal
newSlice := make([]string, 2, 5)  // len=2, cap=5
newSlice[0] = "Mohammad"
newSlice[1] = "Asrofil"
newSlice2 := append(newSlice, "Nadib")

// Copy
toSlice := make([]string, len(newSlice), cap(newSlice))
copy(toSlice, newSlice)
```

**Konsep penting:**
- **Slice** = `[]int` (tanpa angka di bracket)
- **Array** = `[5]int` (ada angka)
- Slice punya 3 hal: **pointer**, **length**, **capacity**

---

## 📖 Bab 10: Map — Key-Value Pair

Map itu kayak **dictionary** atau **object**. Key → Value.

```go
person := map[string]string{
    "name":    "Eko",
    "address": "Subang",
}

fmt.Println(person["name"])
person["age"] = "30"  // nambah

// Make
book := make(map[string]string)
book["title"] = "Buku Golang"
delete(book, "ups")   // hapus key
```

**Note:** Map harus di-initialize (make atau literal). Nilai zero-nya `nil`.

---

## 📖 Bab 11: Function — Blok Kode yang Bisa Dipanggil

### Basic Function
```go
func sayHello() {
    fmt.Println("Hello")
}
```

### With Parameter
```go
func sayHelloTo(firstName string, lastName string) {
    fmt.Println("Hello", firstName, lastName)
}
```

### With Return
```go
func getHello(name string) string {
    return "Hello " + name
}
```

### Multiple Return
```go
func getFullName() (string, string) {
    return "Eko", "Khannedy"
}
firstName, _ := getFullName()  // _ buat ignore
```

### Named Return
```go
func getCompleteName() (firstName, middleName, lastName string) {
    firstName = "Eko"
    middleName = "Kurniawan"
    lastName = "Khannedy"
    return  // otomatis return ketiganya
}
```

### Variadic — Parameter Banyak
```go
func sumAll(numbers ...int) int {
    total := 0
    for _, number := range numbers {
        total += number
    }
    return total
}
sumAll(10, 10, 10)
sumAll(numbers...)  // slice ke variadic
```

---

## 📖 Bab 12: Function Level 2 — Function as Value & Parameter

### Function as Value
Function bisa disimpen di variable:

```go
contoh := getGoodBye
fmt.Println(contoh("Eko"))
```

### Function as Parameter (Callback)
```go
type Filter func(string) string

func sayHelloWithFilter(name string, filter Filter) {
    filteredName := filter(name)
    fmt.Println("Hello", filteredName)
}

sayHelloWithFilter("Anjing", spamFilter)
```

### Anonymous Function (Inline)
```go
registerUser("anjing", func(name string) bool {
    return name == "anjing"
})
```

---

## 📖 Bab 13: Closure — Function yang Ngeremember

Closure = function yang bisa akses variable di **scope luar**.

```go
counter := 0
increment := func() {
    counter++
}
increment()
increment()
fmt.Println(counter)  // 2
```

Variable `counter` "tertangkap" sama function. Ini powerful tapi hati-hati sama side effect!

---

## 📖 Bab 14: Recursive — Function Memanggil Diri Sendiri

Recursive = function yang call diri sendiri. Butuh **base case** biar gak infinite loop:

```go
func factorialRecursive(value int) int {
    if value == 1 {
        return 1
    }
    return value * factorialRecursive(value-1)
}
```

**Mindset:** Pecah masalah jadi sub-masalah yang sama, terus solve yang paling kecil dulu.

---

## 📖 Bab 15: Control Flow — If, Switch, For

### If-Else
```go
if name == "Eko" {
    fmt.Println("Hello Eko")
} else if name == "Budi" {
    fmt.Println("Hello Budi")
} else {
    fmt.Println("Hi!")
}

// If dengan short statement
if length := len(name); length > 5 {
    fmt.Println("Nama panjang")
}
```

### Switch
```go
switch name {
case "Eko":
    fmt.Println("Hello Eko")
case "Budi":
    fmt.Println("Hello Budi")
default:
    fmt.Println("Hi!")
}

// Switch tanpa value (kayak if-else chain)
switch {
case length > 10:
    fmt.Println("Terlalu panjang")
case length > 5:
    fmt.Println("Lumayan")
}
```

### For Loop
```go
// Classic
for i := 1; i <= 10; i++ {
    fmt.Println(i)
}

// Range (foreach)
for index, name := range names {
    fmt.Println(index, name)
}
for _, name := range names {  // ignore index
    fmt.Println(name)
}
```

### Break & Continue
- **Break** — keluar dari loop
- **Continue** — skip iteration ini, lanjut ke next

---

## 📖 Bab 16: Defer — Execute Terakhir

`defer` = "jalanin ini pas function selesai, apapun yang terjadi".

```go
func runApplication() {
    defer logging()
    fmt.Println("Run application")
}
// Output: Run application → Selesai memanggil function
```

**Use case:** Close file, unlock mutex, cleanup. Defer di-execute dalam **LIFO** (last in, first out).

---

## 📖 Bab 17: Struct — Custom Data Structure

Struct = template buat bikin object. Kayak class tapi tanpa inheritance.

```go
type Customer struct {
    Name, Address string
    Age           int
}

eko := Customer{}
eko.Name = "Eko Kurniawan"
eko.Age = 30

// Literal
joko := Customer{Name: "Joko", Address: "Indonesia", Age: 30}
budi := Customer{"Budi", "Indonesia", 30}
```

---

## 📖 Bab 18: Method — Function yang Melekat ke Struct

Method = function dengan "receiver". Bisa akses data struct.

```go
func (customer Customer) sayHello(name string) {
    fmt.Println("Hello", name, "my name is", customer.Name)
}

budi.sayHello("Agus")
```

**Pointer receiver** — kalo mau ubah data asli:
```go
func (man *Man) Married() {
    man.Name = "Mr. " + man.Name
}
```

---

## 📖 Bab 19: Pointer — Reference ke Memory

Pointer = alamat memory. Bukan value-nya, tapi **lokasi** value-nya.

```go
var address1 Address = Address{"Subang", "Jawa Barat", "Indonesia"}
var address2 *Address = &address1  // & = ambil alamat

address2.City = "Bandung"
fmt.Println(address1)  // ikut berubah! Karena nunjuk ke memory yang sama
```

### Operator
- `&` = ambil alamat (reference)
- `*` = dereference (akses value di alamat itu)
- `*T` = type pointer ke T

### new()
```go
var alamat1 *Address = new(Address)
// Bikin pointer ke zero-value Address
```

### Pointer di Function
```go
func ChangeCountryToIndonesia(address *Address) {
    address.Country = "Indonesia"
}
ChangeCountryToIndonesia(&address)
```

---

## 📖 Bab 20: Interface — Kontrak Tanpa Implementasi

Interface = define **behavior** tanpa peduli type-nya. Siapa aja yang punya method sesuai, bisa dipake.

```go
type HasName interface {
    GetName() string
}

func SayHello(value HasName) {
    fmt.Println("Hello", value.GetName())
}

// Person dan Animal implement HasName
person := Person{Name: "Eko"}
SayHello(person)

animal := Animal{Name: "Kucing"}
SayHello(animal)
```

**Mindset:** Interface itu implicit. Gak perlu `implements`. Cukup punya method yang sama.

---

## 📖 Bab 21: Nil — Zero Value buat Reference Types

`nil` = nilai default untuk pointer, map, slice, interface, channel, function. Artinya "belum di-assign".

```go
func NewMap(name string) map[string]string {
    if name == "" {
        return nil
    }
    return map[string]string{"name": name}
}

if data == nil {
    fmt.Println("Data kosong")
}
```

**Penting:** Cek nil sebelum akses, atau bisa panic!

---

## 📖 Bab 22: Any — Tipe Serba Bisa

`any` (alias dari `interface{}`) = bisa nampung type apa aja.

```go
func Ups() any {
    return "Ups"  // bisa return string, int, bool, dll
}
```

**Type Assertions** — convert any balik ke type asli:
```go
var result any = random()
switch value := result.(type) {
case string:
    fmt.Println("String", value)
case int:
    fmt.Println("Int", value)
default:
    fmt.Println("Unknown")
}
```

---

## 📖 Bab 23: Error Handling — Jalan yang Benar

Di Go, error itu **value**. Bukan exception. Return error, cek manual.

```go
func Pembagian(nilai int, pembagi int) (int, error) {
    if pembagi == 0 {
        return 0, errors.New("Pembagian Dengan NOL")
    }
    return nilai / pembagi, nil
}

hasil, err := Pembagian(100, 0)
if err != nil {
    fmt.Println("Error", err.Error())
}
```

### Custom Error
```go
type validationError struct {
    Message string
}

func (v *validationError) Error() string {
    return v.Message
}
```

---

## 📖 Bab 24: Panic & Recover — Emergency Mode

**Panic** = program berhenti karena error critical. **Recover** = tangkep panic biar program gak mati total.

```go
func endApp() {
    message := recover()
    fmt.Println("Terjadi panic", message)
}

func runApp(error bool) {
    defer endApp()
    if error {
        panic("Ups Error")
    }
}
```

**Best practice:** Panic buat kondisi yang bener-bener gak bisa di-handle. Biasanya prefer return error.

---

## 📖 Bab 25: Package & Module — Organize Code

### Import
```go
import "fmt"
import (
    "belajar-golang-dasar/helper"
    "belajar-golang-dasar/database"
)
```

### Access Modifier
- **Uppercase** (SayHello, Application) = **exported** (public)
- **lowercase** (sayGoodBye, version) = **unexported** (private)

### init()
`init()` jalan otomatis sebelum `main()`. Biasanya buat setup:

```go
// database/mysql.go
func init() {
    connection = "MySQL"
}
```

### Blank identifier
```go
import _ "belajar-golang-dasar/internal"
// Import cuma buat jalanin init(), gak pake symbol-nya
```

---

## Epilog: What's Next?

Lu udah nelusuri dasar-dasar Go! Next steps:
- **Concurrency** — goroutine & channel
- **Standard library** — net/http, encoding/json, dll
- **Web framework** — Gin, Echo, Fiber
- **Database** — GORM, sqlx

Keep coding, Asrofil! Golang itu rewarding. Semakin dalem lu belajar, semakin ketagihan. 🚀

---

*Dikompilasi dari folder belajar-dasar-golang. Semua contoh based on materi course. Good luck!*
