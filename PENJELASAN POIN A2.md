# A. SYSTEM DESIGN TEST

## A.1 Gambaran Umum Sistem

Sistem yang dirancang merupakan **platform pembelian tiket bioskop secara online** yang beroperasi dalam skala nasional dan memiliki banyak cabang di berbagai kota. Sistem ini memungkinkan customer untuk melakukan pembelian tiket secara online kapan pun, dengan jaminan bahwa **kursi yang telah dipilih tidak dapat digunakan oleh customer lain**.

Fokus utama perancangan sistem ini adalah:

* Konsistensi pemilihan kursi (tidak terjadi double booking)
* Performa sistem yang tetap stabil meskipun diakses oleh banyak user secara bersamaan
* Pencatatan tiket yang terjual secara akurat
* Mekanisme refund dan pembatalan dari pihak bioskop

---

## A.2 Gambaran Flowchart Sistem

Berikut adalah alur sistem pembelian tiket bioskop yang dapat direpresentasikan dalam bentuk flowchart (topologi ini nantinya dapat digambar ulang pada platform draw.io).

### Alur Pembelian Tiket

1. User membuka aplikasi
2. User memilih kota dan cabang bioskop
3. User memilih film dan jadwal tayang
4. Sistem menampilkan denah kursi (seat map)
5. User memilih kursi
6. Sistem melakukan proses penguncian kursi (seat locking)
7. User melakukan proses checkout
8. Sistem memproses pembayaran
9. Sistem mengonfirmasi transaksi
10. Sistem menyimpan data tiket dan memperbarui status kursi
11. Proses selesai

Apabila kursi yang dipilih telah dikunci oleh user lain, sistem akan menampilkan informasi bahwa kursi tersebut tidak tersedia dan user diminta untuk memilih kursi lain.



## A.3 Sistem Pemilihan Tempat Duduk (Seat Selection System)

### Permasalahan

Dalam sistem ticketing berskala nasional, banyak user dapat mengakses jadwal dan memilih kursi yang sama secara bersamaan. Tanpa mekanisme khusus, kondisi ini dapat menyebabkan **double booking**.

### Solusi

Sistem menggunakan mekanisme **seat locking berbasis Redis** untuk memastikan bahwa kursi yang dipilih hanya dapat digunakan oleh satu user dalam satu waktu.

### Mekanisme Seat Locking

* Ketika user memilih kursi, sistem akan mencoba mengunci kursi tersebut di Redis.
* Proses locking dilakukan secara atomic menggunakan Redis (`SETNX`).
* Lock memiliki waktu kedaluwarsa (TTL), misalnya 5 menit.
* Selama lock aktif, user lain tidak dapat memilih kursi tersebut.
* Jika transaksi berhasil, lock akan dihapus dan kursi disimpan secara permanen di database.
* Jika transaksi gagal atau user tidak menyelesaikan pembayaran hingga TTL habis, lock akan otomatis dilepas.

Contoh struktur key Redis:

```
seat_lock:{schedule_id}:{seat_number}
```

---

## A.4 Sistem Pencatatan dan Restok Tiket

### Status Kursi

Sistem menggunakan status kursi sebagai berikut:

* **AVAILABLE**: Kursi tersedia dan belum dipilih
* **LOCKED**: Kursi sedang dikunci oleh user
* **BOOKED**: Kursi telah dibayar dan tiket telah diterbitkan
* **RELEASED**: Kursi dilepas kembali (refund atau pembatalan)

### Pencatatan Tiket

* Database PostgreSQL digunakan sebagai **source of truth** untuk data tiket dan transaksi.
* Redis hanya digunakan untuk state sementara (seat locking).
* Setelah pembayaran berhasil, data tiket dan kursi akan disimpan secara permanen di database dalam satu transaksi atomik.

---

## A.5 Mekanisme Refund dan Pembatalan dari Pihak Bioskop

Apabila terjadi pembatalan jadwal tayang dari pihak bioskop, sistem akan menjalankan alur berikut:

1. Status jadwal tayang diubah menjadi **CANCELLED**
2. Sistem mengambil seluruh tiket yang telah terjual pada jadwal tersebut
3. Sistem menandai tiket sebagai **REFUNDED**
4. Sistem melepaskan kursi yang telah dibooking
5. Sistem mencatat proses refund
6. User menerima notifikasi pembatalan dan refund

Pada implementasi nyata, proses refund akan terintegrasi dengan payment gateway.
Namun dalam konteks technical test ini, pembayaran dan refund diasumsikan selalu berhasil, dengan catatan bahwa integrasi payment gateway dapat ditambahkan di tahap berikutnya.

---

## A.6 Pertimbangan Performa dan Skalabilitas

Beberapa pertimbangan teknis yang diterapkan dalam sistem ini:

* Penggunaan Redis untuk mengurangi beban database utama
* Operasi seat locking yang bersifat atomic untuk mencegah race condition
* API bersifat stateless sehingga mudah di-scale secara horizontal
* Database transaction digunakan untuk menjaga konsistensi data

Dengan pendekatan ini, sistem dapat menangani trafik tinggi dan tetap menjamin konsistensi pemilihan kursi.

Kembali ke [README](README.md)