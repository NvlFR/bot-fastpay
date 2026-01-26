<?php

date_default_timezone_set('Asia/Jakarta');

$Merah = "\033[31m";
$Hijau = "\033[32m";
$Kuning = "\033[33m";
$Biru = "\033[34m";
$Ungu = "\033[35m";
$Cyan = "\033[36m";
$Putih = "\033[37m";

//variable penting
$jam = "[".date("H:i:s")."]";
$host = "https://gds-id.sqiva.com";
$tab = readline("ini tab ke berapa: ");


include "includer.php";


if(!file_exists("login_{$tab}.json")){
	echo "Login ke gds sqiva dahulu\n";
	$username = readline("Username: ");
	$password = readline("Password: ");
	$simpan = Fungsi::pretty(["username" => $username,"password" => $password]);
	file_put_contents("login_{$tab}.json",$simpan);
    $chatId = trim(readline("chatId telegram: "));
	file_put_contents("chatId_{$tab}",$chatId);
    $em = readline("Masukan Email: ");
	file_put_contents("EMAIL_{$tab}",$em);
}else{
	$username = Fungsi::parse(file_get_contents("login_{$tab}.json"))['username'];
	$password = Fungsi::parse(file_get_contents("login_{$tab}.json"))['password'];
}


//bagian untuk memastikan cookie & email tersedia
$cookie = @file_get_contents("lastcookie_{$tab}");
echo "{$Kuning}informasi:$Putih Anda saat ini berada di Tab ke $tab\n";

//bagian untuk menampilkan menu & managemen cookie
echo "1.Jalankan bot$Putih\n";
echo "2.Log out\n";

echo "pilih menu :: $Kuning";
$menu = trim(fgets(STDIN));
if($menu == 1){
    $cookie = @file_get_contents("lastcookie_{$tab}");
    $session = getBalance($cookie) ?? '';
    if($session == null){
        echo "tidak ada sesi tersimpan,mencoba login...\n";
        $login = Fungsi::parse(signin($username,$password));
	    $cookie = $login['cookie'];
    }
}elseif($menu == 2){
    signout(file_get_contents("lastcookie_{$tab}"));
	exit;
}





//bagian untuk menampilkan list stasiun
$stas = file_get_contents("https://pastebin.com/raw/Fu0Dd5PF");
$stasiunlist = json_decode($stas, true);
usort($stasiunlist, function($a, $b) {
    return strcmp($a['station_name'], $b['station_name']);
});
foreach($stasiunlist as $mer => $station){
    $pjno = strlen($mer);
    $panj = strlen($station["city"]);
    if($panj == null){$panj = 0;
    }$sc = 33-strlen($station["station_name"]);
    if($sc <= 0){$sc = 1;
    }$sp = 25-$panj;
    if($sp <= 0){$sc = 11;
    }$sj = 4-$pjno;
    if($sj <= 0){$sj = 1;}
    echo "[$mer]".str_repeat(" ",$sj)." stasiun ".$Hijau.$station["station_name"].str_repeat(" ",$sc).$Putih." | code: ".$Hijau.$station["station_code"].$Putih.PHP_EOL;
}

//bagian untuk menampilkan jadwal
echo "\n{$Putih}Stasiun keberangkatan :: $Kuning";
$stKeberangkatan = strtoupper(trim(fgets(STDIN)));
echo "{$Putih}Stasiun tujuan        :: $Kuning";
$stTujuan = strtoupper(trim(fgets(STDIN)));

echo "\n{$Putih}Tanggal $Merah({$Putih}29/09/2024$Merah)$Putih  ::$Kuning ";
$tgKeberangkatan = trim(fgets(STDIN));
$tgKeberangkatan = str_replace("-","/",$tgKeberangkatan);
echo "{$Putih}Jumlah Dewasa         ::$Kuning ";
$jmDewasa = trim(fgets(STDIN));
echo "{$Putih}Jumlah Anak           :: $Kuning";
$jmAnak = trim(fgets(STDIN));
echo "{$Putih}Jeda Spam (ms)        :: $Kuning";
$delay = trim(fgets(STDIN));
if(!$delay) $delay = 0;
echo "\n";

$search = carikereta($stKeberangkatan,$stTujuan,$tgKeberangkatan,$jmDewasa,$jmAnak);

foreach($search as $no => $json){
	$berangkat = $json['DEP_DATETIME'];$sampai = $json['ARV_DATETIME'];$kereta = $json['TRANSPORTER_NAME'];$kelas = $json['CLASS'] . " " . $json['SUBCLASS'];;$harga = $json['ADULT_FARE'];	$avail = $json['AVB'];
	$ORG = $json['ORG'];$DES = $json['DES'];$VENDOR = $json['VENDOR'];$TRANSPORTER_ID = $json['TRANSPORTER_ID'];$DEP_DATETIME = $json['DEP_DATETIME'];$ARV_DATETIME = $json['ARV_DATETIME'];
	$DEP_DATE = $json['DEP_DATE'];$ARV_DATE = $json['ARV_DATE'];$CLASS = $json['CLASS'];$TRANSPORTER_NO = $json['TRANSPORTER_NO'];$TRANSPORTER_NAME = $json['TRANSPORTER_NAME'];$SUBCLASS = $json['SUBCLASS'];
	$ADULT_FARE = $json['ADULT_FARE'];$ADULT_DISCOUNT = $json['ADULT_DISCOUNT'];$CHILD_FARE = $json['CHILD_FARE'];$CHILD_DISCOUNT = $json['CHILD_DISCOUNT'];$INFANT_FARE = $json['INFANT_FARE'];$INFANT_DISCOUNT = $json['INFANT_DISCOUNT'];
	$AVB = $json['AVB'];$EXCEED_BOOKING_TIME = $json['EXCEED_BOOKING_TIME'];$PROP_SCHEDULE_ID = $json['PROP_SCHEDULE_ID'];$CLASS_ID = $json['CLASS_ID'];$ORG_ID = $json['ORG_ID'];$DES_ID = $json['DES_ID'];
	$TRIP_ID = $json['TRIP_ID'];$TRIP_DATE = $json['TRIP_DATE'];$DEP_DATE_2 = $json['DEP_DATE_2'];$gabungan = "$kereta ($kelas)";$bsampai = "$berangkat > $sampai";
	$pj_no = strlen($no);$pj_transporter_no = strlen($TRANSPORTER_NO);$pj_kelas = strlen($gabungan);$pj_berangkat = strlen($berangkat);$pj_sampai = strlen($bsampai);$pj_harga = strlen($harga);
	$p_no = 5 - $pj_no;
	if($p_no <= 0){$p_no = 1;}
	$p_transporter_no = 8 - $pj_transporter_no;
	if($p_transporter_no <= 0){$p_transporter_no = 1;}
	$p_kelas = 35 - $pj_kelas;
	if($p_kelas <= 0){$p_kelas = 1;}
	$p_berangkat = 10 - $pj_berangkat;
	if($p_berangkat <= 0){$p_berangkat = 1;}
	$p_sampai = 10 - $pj_sampai;
	if($p_sampai <= 0){$p_sampai = 1;}
	$p_harga = 7 - $pj_harga;
	if($p_harga <= 0){$p_harga = 1;}
	if($avail == 0){$wr = $Merah;}else{$wr = $Hijau;}

	echo "{$Putih}[$no]".str_repeat(" ",$p_no).$wr;
	echo "[$TRANSPORTER_NO]".str_repeat(" ",$p_transporter_no);
	echo "$gabungan".str_repeat(" ",$p_kelas);
	echo "$Putih|$wr $bsampai".str_repeat(" ",$p_sampai);
	echo "$Putih|$wr $harga".str_repeat(" ",$p_harga);
	echo "$Putih|$wr $avail\n";
} 

echo "\n{$Putih}Pilih Kereta        ::$Kuning ";
$plKereta = trim(fgets(STDIN));
$json = $search[$plKereta];

$ORG = $json['ORG'];$DES = $json['DES'];$VENDOR = $json['VENDOR'];$TRANSPORTER_ID = $json['TRANSPORTER_ID'];$DEP_DATETIME = $json['DEP_DATETIME'];$ARV_DATETIME = $json['ARV_DATETIME'];
$DEP_DATE = $json['DEP_DATE'];$ARV_DATE = $json['ARV_DATE'];$CLASS = $json['CLASS'];$TRANSPORTER_NO = $json['TRANSPORTER_NO'];$TRANSPORTER_NAME = $json['TRANSPORTER_NAME'];
$SUBCLASS = $json['SUBCLASS'];$ADULT_FARE = $json['ADULT_FARE'];$ADULT_DISCOUNT = $json['ADULT_DISCOUNT'];$CHILD_FARE = $json['CHILD_FARE'];$CHILD_DISCOUNT = $json['CHILD_DISCOUNT'];
$INFANT_FARE = $json['INFANT_FARE'];$INFANT_DISCOUNT = $json['INFANT_DISCOUNT'];$AVB = $json['AVB'];$EXCEED_BOOKING_TIME = $json['EXCEED_BOOKING_TIME'];$PROP_SCHEDULE_ID = $json['PROP_SCHEDULE_ID'];
$CLASS_ID = $json['CLASS_ID'];$ORG_ID = $json['ORG_ID'];$DES_ID = $json['DES_ID'];$TRIP_ID = $json['TRIP_ID'];$TRIP_DATE = $json['TRIP_DATE'];$DEP_DATE_2 = $json['DEP_DATE_2'];

//formulir data diri
$nmbasic = Fungsi::nama();
$nmPemesan = $nmbasic;
$hpPemesan = "081".rand(100000000,999999999);
$emPemesan = file_get_contents("EMAIL_{$tab}");

echo "{$Putih}Nama Pemesan        :: $Kuning".$nmPemesan.PHP_EOL;
echo "{$Putih}Phone Pemesan       :: $Kuning".$hpPemesan.PHP_EOL;
echo "{$Putih}Email Pemesan       :: $Kuning".$emPemesan.PHP_EOL;
echo "\n";

for($dws = 0; $dws < $jmDewasa; $dws++){
	echo "{$Putih}Nama Penumpang $dws    ::$Kuning ";
	$nmPenumpangd = trim(fgets(STDIN));
	echo "{$Putih}NIK Penumpang $dws     ::$Kuning ";
	$nikPenumpangd = trim(fgets(STDIN));
	echo "\n";
	$op=fopen("{$tab}dewasa.txt","a+");
    fputs($op,"dataPassenger[adult][$dws][name]=$nmPenumpangd&dataPassenger[adult][$dws][identity]=$nikPenumpangd&dataPassenger[adult][$dws][saveMember]=0&dataPassenger[adult][$dws][idType]=KTP&");
    fclose($op);
}
if($jmAnak > 0){
	for($ank = 0; $ank < $jmAnak; $ank++){
		echo "{$Putih}Nama Anak $dws         ::$Kuning ";
		$nmPenumpanga = trim(fgets(STDIN));
		echo "{$Putih}NIK Anak $dws          ::$Kuning ";
		$nikPenumpanga = trim(fgets(STDIN));
		echo "\n";
		$op=fopen("{$tab}anak.txt","a+");
    	fputs($op,"dataPassenger[infant][$ank][name]=$nmPenumpanga&dataPassenger[infant][$ank][identity]=$nikPenumpanga&dataPassenger[infant][$ank][saveMember]=0&dataPassenger[infant][$ank][idType]=KTP&");
    	fclose($op);
	}
}

$dwasa = file_get_contents("{$tab}dewasa.txt");
$anakk = file_get_contents("{$tab}anak.txt") ?? '';



//startbot

echo "{$Putih}[".date("H:i:s")."] info  : pemesan $Hijau$nmPemesan$Putih | $Hijau$hpPemesan$Putih\n\n";

for($spam = 1; $spam >= 1; $spam++){

    if($spam % 9 == 0){
	    $nmPemesan = Fungsi::nama();
	    $hpPemesan = "081".rand(100000000,999999999);
	    echo "$Putih\n[".date("H:i:s")."] info  : pemesan $Hijau$nmPemesan$Putih | $Hijau$hpPemesan$Putih\n\n";
    }

    if($delay > 0) usleep($delay * 1000); // delay in microseconds

    $payload = "dataSchedule[0][11]=true&dataSchedule[0][ORG]=$ORG&dataSchedule[0][DES]=$DES&dataSchedule[0][VENDOR]=$VENDOR&dataSchedule[0][TRANSPORTER_ID]=$TRANSPORTER_ID&dataSchedule[0][DEP_DATETIME]=$DEP_DATETIME&dataSchedule[0][ARV_DATETIME]=$ARV_DATETIME&dataSchedule[0][DEP_DATE]=$DEP_DATE&dataSchedule[0][ARV_DATE]=$ARV_DATE&dataSchedule[0][CLASS]=$CLASS&dataSchedule[0][TRANSPORTER_NO]=$TRANSPORTER_NO&dataSchedule[0][TRANSPORTER_NAME]=$TRANSPORTER_NAME&dataSchedule[0][SUBCLASS]=$SUBCLASS&dataSchedule[0][ADULT_FARE]=$ADULT_FARE&dataSchedule[0][ADULT_DISCOUNT]=$ADULT_DISCOUNT&dataSchedule[0][CHILD_FARE]=$CHILD_FARE&dataSchedule[0][CHILD_DISCOUNT]=$CHILD_DISCOUNT&dataSchedule[0][INFANT_FARE]=$INFANT_FARE&dataSchedule[0][INFANT_DISCOUNT]=$INFANT_DISCOUNT&dataSchedule[0][AVB]=$AVB&dataSchedule[0][EXCEED_BOOKING_TIME]=$EXCEED_BOOKING_TIME&dataSchedule[0][PROP_SCHEDULE_ID]=$PROP_SCHEDULE_ID&dataSchedule[0][CLASS_ID]=$CLASS_ID&dataSchedule[0][ORG_ID]=$ORG_ID&dataSchedule[0][DES_ID]=$DES_ID&dataSchedule[0][TRIP_ID]=$TRIP_ID&dataSchedule[0][TRIP_DATE]=$TRIP_DATE&dataSchedule[0][DEP_DATE_2]=$DEP_DATE_2&dataCaller[title]=Mr.&dataCaller[name]=$nmPemesan&dataCaller[phone]=$hpPemesan&dataCaller[email]=$emPemesan&dataCaller[saveMember]=0&$dwasa\n$anakk\ncaptchaResponse=6LeZfY0UAAAAAJx9ydrLBlRh-NjlWNxFntsWjPus";

    $payload = str_replace(PHP_EOL, null, $payload);

	$order = Fungsi::curl2(headers(true,$cookie),"$host/transaction/booking-rail/insert-booking",false,customUrlEncode($payload));
	$code = Fungsi::parse($order)['code'];
	$available = Fungsi::parse($order)['errStr'];
	if($available == 'No Seat Available'){
		echo "{$Putih}[".date("H:i:s")."] status:$Merah Tidak ada kursi tersedia,mengulang spam$Putih\n";
		Fungsi::timer($waktu);
		continue;
	}elseif($available == 'Tidak dapat melakukan booking pada jadwal ini, karena anda terdeteksi melakukan booking dengan tidak normal.'){
		echo "{$Putih}[".date("H:i:s")."] status:$Kuning terdeteksi melakukan booking dengan tidak normal,Mengganti data ...$Putih\n";
		$nmPemesan = Fungsi::nama();
		$hpPemesan = "081".rand(100000000,999999999);
		echo "{$Putih}[".date("H:i:s")."] info  : pemesan $Hijau$nmPemesan$Putih | $Hijau$hpPemesan$Putih\n";
		continue;
	}
	if($code){
		$bookingcode = bookingcode($code);
		$asl = $ORG;
		$tju = $DES;
		$br = $DEP_DATETIME;
		$pl = $ARV_DATETIME;
		$kr = $TRANSPORTER_NAME." (".$CLASS." ".$SUBCLASS.")";

		$pem = Fungsi::explo('[name]=','&data',$dwasa);
		$nik = Fungsi::explo('[identity]=','&data',$dwasa);

		$waktu_sekarang = strtotime('+30 minutes');
		$waktu_format = date('d F \p\u\k\u\l H:i', $waktu_sekarang);


		echo $Putih."[".date("H:i:s")."] Booking Success\n";
		echo "[".date("H:i:s")."] Booking Code : $Hijau$bookingcode\n\n";
		echo "{$Putih}Kereta       : $Kuning$kr\n";
		echo "{$Putih}Pemesan      : $Kuning$nmPemesan\n\n";
		echo "{$Putih}Pemumpang    : $Kuning$pem\n";
		echo "{$Putih}NIK          : $Kuning$nik\n";

		$pesan = "NOTIFIKASI BOT GDSID\n\nkode booking: $bookingcode\n\n\nPemesan: $nmPemesan\nEmail: $emPemesan\n\n\nKereta: $kr\nBerangkat: $br\nSampai: $pl\nHarga per tiket: $ADULT_FARE\n\n\ndari $asl ke $tju\n\n\npemumpang: $pem\nNIk: $nik\n\nExpired: $waktu_format";
		sendMessageToTelegram(file_get_contents("chatId_{$tab}"),$pesan);
		break;
	}else{
		echo "{$Putih}[".date("H:i:s")."] Booking Code kosong (error) response => $Merah".$order.$Putih;
		continue;
	}
}

//all function

function headers($xml = 0,$cookie = 0){
	if($cookie){
		$headers[] = "Cookie: GDS=$cookie;";
	}
	if($xml){
		$headers[] = "X-Requested-With: XMLHttpRequest";
	}
	$headers[] = "Accept-Language: en-US,en;q=0.9";
	$headers[] = "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.6668.71 Safari/537.36";
	$headers[] = "Connection: keep-alive";
	$headers[] = "Content-Type: application/x-www-form-urlencoded; charset=UTF-8";

	return $headers;
}
function signin($username,$password){
	global $Putih,$Hijau,$Merah,$Kuning,$tab;
	global $host;

	$request = Fungsi::curl(headers(true),"$host/login/login",false,"username=$username&password=$password");
	$head = base64_decode($request['head']);
	$body = base64_decode($request['body']);
	$parsedBody = Fungsi::parse($body);
	
	// Extract cookie from the first response
	$cookie = @Fungsi::explo("Set-Cookie: GDS=",";",$head);
	
	if(isset($parsedBody['errNum']) && $parsedBody['errNum'] == 999) {
		echo "{$Kuning}OTP Diperlukan! Cek email/HP anda.{$Putih}\n";
		$otpCode = readline("Masukkan Kode OTP: ");
		
		// Use the cookie from the first response for the OTP request
		$reqOtp = Fungsi::curl(headers(true, $cookie),"$host/login/check-otp",false,"username=$username&password=$password&otp=$otpCode");
		$head = base64_decode($reqOtp['head']);
		$body = base64_decode($reqOtp['body']);
		$parsedBody = Fungsi::parse($body);
		
		// Update cookie if a new one is set
		$newCookie = @Fungsi::explo("Set-Cookie: GDS=",";",$head);
		if($newCookie) $cookie = $newCookie;
	}

	$userId = @$parsedBody['result']['USER_ID'];
	
	if($userId == null){
		echo "{$Putih}login error,log => ".$Merah.json_encode($parsedBody).$Putih.PHP_EOL;
		exit;
	}
	file_put_contents("lastcookie_{$tab}",$cookie);


	echo "{$Putih}login sebagai:$Hijau $userId\n";
	echo "{$Putih}login token  :$Hijau $cookie\n\n";
	
	return Fungsi::pretty(["userId" => $userId, "cookie" => $cookie]);
}

function carikereta($ori,$dep,$tgl,$dewasa,$anak){
	global $host,$cookie,$Putih,$Hijau,$Merah;
;
	$request = Fungsi::curl2(headers(true,$cookie),"$host/transaction/booking-rail/get-rails",false,"origin=$ori&destination=$dep&departureDate=".urlencode($tgl)."&returnDate=&returnStatus=0&adultQuantity=$dewasa&infantQuantity=$anak");
	$transporterId = Fungsi::parse($request)['data'][0]['ID'];
	if($transporterId == null){
		file_put_contents('transporterid.log',$request);
		echo "{$Merah}transporterId tidak ditemukan,script dihentikan untuk mencegah error,log tersimpan di tranporterid.log$Putih\n";
		exit;
	}

	$request = Fungsi::curl2(headers(true,$cookie),"$host/transaction/booking-rail/get-schedule-from-rail",false,"origin=$ori&destination=$dep&departureDate=".urlencode($tgl)."&adultQuantity=$dewasa&infantQuantity=$anak&transporterId=$transporterId");
	$json = Fungsi::parse($request);
	$errortest = $json['errStr'];
	if($errortest != null){
		echo "{$Putih}Error :$Merah $errortest";
		exit;
	}
	return $json['schedule'];
}

function bookingcode($code){
	global $host,$cookie;
	$request = Fungsi::curl2(headers(true,$cookie),"$host/transaction/booking-rail/search-route",false,"sort=id&order=asc&offset=0&limit=10&gdsBookCode=$code");
	$json = Fungsi::parse($request)['data'][0];
    $booking = $json['BOOK_CODE'] ?? Fungsi::parse($request)['errStr'];
    
    return $booking;
}

function customUrlEncode($urlString) {
    $urlString = preg_replace('/\[/','%5B', $urlString);
    $urlString = preg_replace('/\]/','%5D', $urlString);

    $pairs = explode('&', $urlString);
    $encodedPairs = [];

    foreach ($pairs as $pair) {
        $parts = explode('=', $pair, 2);
        if (count($parts) === 2) {
            $key = $parts[0];
            $value = urlencode($parts[1]);
            $encodedPairs[] = $key . '=' . $value;
        } else {
            $encodedPairs[] = $parts[0];
        }
    }
    return implode('&', $encodedPairs);
}

function signout($cookie){
	global $host;
	Fungsi::curl(headers(null,$cookie),"$host/login/logout",null);

	echo "permintaan logout telah dikirim\n";
}

function getBalance($cookie){
	global $host;
	$request = Fungsi::curl2(headers(null,$cookie),"$host/company/get-balance",false);
	file_put_contents('getBalance.log',$request);
	$balance = Fungsi::parse($request)['data'][0]['BALANCE'] ?? null;
	return $balance;
}

function sendMessageToTelegram($chat_id, $message) {
    $bot_token = '7029497078:AAEitqHNlHl6N3k-PkwdVeoR1fKrcq0MzeY';
    $url = "https://api.telegram.org/bot$bot_token/sendMessage";
    $data = [
        'chat_id' => $chat_id,
        'text' => $message
    ];

    $ch = curl_init();

    curl_setopt($ch, CURLOPT_URL, $url);
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    curl_setopt($ch, CURLOPT_POST, true);
    curl_setopt($ch, CURLOPT_POSTFIELDS, http_build_query($data));
    $response = curl_exec($ch);
    if (curl_errno($ch)) {
        echo 'Error:' . curl_error($ch);
    }
    curl_close($ch);
    return $response;
}