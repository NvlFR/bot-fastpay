file ini adalah blueprint update besar yang mana tadinya itu web target nya itu adalah web gds sekarang jadi pindah ke website https://loket2-fastpay.bmsecure.id/

nah flow singkatnya itu kayak gini bro

flow secara user ya

ketika user akses web nya https://loket2-fastpay.bmsecure.id/ dia harus login dulu dan harus isi form ini
Nomor Handphone Anda: 082210128824
Masukkan Pin Anda: 778899

lalu klik masuk

setelah klik masuk dia akan disuruh buat milih kirim otp nya masu lewat mana, nah biasanya bakal pilih lewat whatsapp aja

Pilih Metode Pengiriman KEY
Silakan pilih metode pengiriman KEY untuk melanjutkan proses login

Whatsapp

ke **\*\*\*\***8824

SMS

ke **\*\*\*\***8824

lalu setelah mendapatkan otp nya dia akan masuk ke halaman utama nya lalu pilih menu Reservasi Kereta Api

setelah di klik dia akan menuju kesini https://tiket-fastpay.bmsecure.id/kereta

nah disini

1.pilih rute
stasiun asal:
stasiun tujuan

2.pilih waktu berangkat
3.jumlah penumpang
dewasa :
bayi :

lalu klik cari sekarang

nah setelah di klik cari sekarang dia akan menampilkan list kereta api nya lengkap ada kereta,berangkat,tiba, durasi,kursi dan harga

nah sebenernya konsep nya itu sama aja sih kayak bot gds sebelumnya tapi ada yang bikin beda yaitu sekarang si bot itu bukan checkout paksa atau spamm tapi disini cuma bisa sekali checkout aja nah si client gua itu minta nya supaya bisa rotasi mencari ticketnya bro nah kita bakal pake goroutine supaya cepat mencari ticketnya

jadi kalo kereta yang di pilih sama gua itu masih kagak ada si bot harus nunggu dulu sampe ada tapi nih masalahnya website nya itu telat updatenya kursi udah ada atau belumnya bro nah usahakan sebelum websitenya update si bot itu harus bisa menemukan ticketnya gitu

nah terus konsep nya itu untuk goroutine nya kayak gini si client gua itu bakal input banyak penumpang bro nah ketika di runn all worker dia bakal cari ticketnya dan barengan semunya misal
ada 10 data penumpang masing masing dia itu engga bakal cari satu satu bro tapi rotasi bro misal kereta yang dipilih belum ada dia diem aja atau kalo bisa dia harus bisa nangkap ticketnya sebelum update di website nya

nah jadi si bot nya itu harus bisa rotasi misal pake data penumpang 1 gagal menemukan kursinya maka si bot nya itua bakal tetep berjalan gitu dan dan dia bakal rotasi misal pake data 1 engga ketemu kereta nya nah untuk yang data dua nya dia dapet bro

]
=== TAB WORKER ss (Interactive Mode) ===
[1] Bridging Session to Tiket FastPay...
[1] Posting SSO Token to https://tiket-fastpay.bmsecure.id/login/serverside/pesawat...
[1] Bridge Success!
[INFO] Visiting Dashboard (https://tiket-fastpay.bmsecure.id/) to warm-up session...

[INFO] Mencari Jadwal Kereta...
[DEBUG] Searching PSE -> CNP on 20-02-2026 (Endpoint: https://tiket-fastpay.bmsecure.id/kereta/cari_kereta)

[ERROR] Search Failed: search failed or redirected. Check last_search_response.html
novalftr@novalftr-1405:~/project-root/bot-fastpay$
