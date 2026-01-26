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
$host = "https://gds-id.sqiva.com";

// Argument Parsing for Worker Mode
$options = getopt("", ["task:", "tab:"]);
$isWorker = isset($options['task']);
$workerTabId = $options['tab'] ?? 1;

if ($isWorker) {
    $tab = $workerTabId;
    $taskId = $options['task'];
    echo "Starting Worker Process [Task: $taskId, Tab: $tab]...\n";
} else {
    $tab = 1; // Default for Manager Mode if needed, but Manager handles multiple tabs
}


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
//bagian untuk menampilkan menu & managemen cookie
echo "1.Jalankan bot$Putih\n";
echo "2.Log out\n";
echo "3.Multi-Tab Manager (Parallel)\n";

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
}elseif($menu == 3){
    // Multi-Tab Manager Logic
    // Step 0: Ensure logged in
    $cookie = @file_get_contents("lastcookie_1"); // Use Tab 1 as master session
    $session = getBalance($cookie) ?? '';
    if($session == null){
        echo "Sesi Master tidak ditemukan. Silakan Login di Menu 1 (Tab 1) terlebih dahulu.\n";
        exit;
    }

    // Check for existing config
    $useExisting = false;
    if (file_exists("task_1.json")) {
        echo "\n{$Hijau}Ditemukan konfigurasi tersimpan (task_1.json).{$Putih}\n";
        echo "Gunakan konfigurasi yang ada? (y/n) :: {$Kuning}";
        $ask = trim(fgets(STDIN));
        if (strtolower($ask) == 'y') $useExisting = true;
    }

    if ($useExisting) {
        $files = glob("task_*.json");
        $maxTab = count($files);
        echo "{$Putih}Ditemukan $maxTab file konfigurasi.\n";
        echo "Berapa tab yang ingin dijalankan? (Max: $maxTab) :: {$Kuning}";
        $tabCount = trim(fgets(STDIN));
        
        if (!is_numeric($tabCount) || $tabCount < 1) $tabCount = 1;
        if ($tabCount > $maxTab) $tabCount = $maxTab;

    } else {
        echo "{$Putih}Masukkan Jumlah Tab yang ingin dijalankan: {$Kuning}";
        $tabCount = trim(fgets(STDIN));

        if (!is_numeric($tabCount) || $tabCount < 1) {
            echo "{$Merah}Jumlah tab tidak valid!\n";
            exit;
        }
    }

    // Step 1: Configuration Loop
    for ($i = 1; $i <= $tabCount; $i++) {
        
        if ($useExisting && file_exists("task_{$i}.json")) {
            $data = json_decode(file_get_contents("task_{$i}.json"), true);
            $trName = $data['train']['TRANSPORTER_NAME'] ?? 'Unknown Train';
            $psName = $data['passengers']['adult'][0]['name'] ?? 'Unknown Passenger';
            echo "\n{$Ungu}=== LOAD CONFIG TAB KE-$i ==={$Putih}\n";
            echo "Kereta   : $trName\n";
            echo "Pemesan  : $psName\n";
            echo "{$Hijau}Config Loaded!{$Putih}\n";
            continue; 
        }

        echo "\n{$Ungu}=== KONFIGURASI TAB KE-$i ==={$Putih}\n";
        
        // Search & Select Train Logic (Reused)
        echo "\n{$Putih}Stasiun keberangkatan :: $Kuning";
        $stKeberangkatan = strtoupper(trim(fgets(STDIN)));
        echo "{$Putih}Stasiun tujuan        :: $Kuning";
        $stTujuan = strtoupper(trim(fgets(STDIN)));
        echo "\n{$Putih}Tanggal $Merah({$Putih}29/09/2024$Merah)$Putih  ::$Kuning ";
        $tgKeberangkatan = str_replace("-","/", trim(fgets(STDIN)));
        echo "{$Putih}Jumlah Dewasa         ::$Kuning ";
        $jmDewasa = trim(fgets(STDIN));
        echo "{$Putih}Jumlah Anak           :: $Kuning";
        $jmAnak = trim(fgets(STDIN));


        echo "{$Putih}Jeda Spam (detik)       :: $Kuning";
        $delay = trim(fgets(STDIN));
        if(!$delay) $delay = 0;

        $search = carikereta($stKeberangkatan,$stTujuan,$tgKeberangkatan,$jmDewasa,$jmAnak);
        
        // Show Schedules
         foreach($search as $no => $json){
            $berangkat = $json['DEP_DATETIME'];$sampai = $json['ARV_DATETIME'];$kereta = $json['TRANSPORTER_NAME'];$kelas = $json['CLASS'] . " " . $json['SUBCLASS'];;$harga = $json['ADULT_FARE'];	$avail = $json['AVB'];
            // ... (Display Logic same as original, shortened for brevity if possible, but keeping original structure)
            $gabungan = "$kereta ($kelas)";$bsampai = "$berangkat > $sampai";
            $avail = $json['AVB'];
            if($avail == 0){$wr = $Merah;}else{$wr = $Hijau;}
             echo "{$Putih}[$no] $wr $gabungan | $bsampai | $avail\n";
         }
         
        echo "\n{$Putih}Pilih Kereta (Tab $i) ::$Kuning ";
        $plKereta = trim(fgets(STDIN));
        $selectedTrain = $search[$plKereta];

        // Passenger Details
        $passengers = [];
        for($dws = 0; $dws < $jmDewasa; $dws++){
            echo "{$Putih}Nama Penumpang $dws    ::$Kuning ";
            $nm = trim(fgets(STDIN));
            echo "{$Putih}NIK Penumpang $dws     ::$Kuning ";
            $nik = trim(fgets(STDIN));
            $passengers['adult'][] = ['name' => $nm, 'identity' => $nik];
        }
        if($jmAnak > 0){
             for($ank = 0; $ank < $jmAnak; $ank++){
                echo "{$Putih}Nama Anak $ank         ::$Kuning ";
                $nm = trim(fgets(STDIN));
                echo "{$Putih}NIK Anak $ank          ::$Kuning ";
                $nik = trim(fgets(STDIN));
                $passengers['infant'][] = ['name' => $nm, 'identity' => $nik];
             }
        }

        // Save Task Configuration
        $taskData = [
            'train' => $selectedTrain,
            'passengers' => $passengers,
            'delay' => $delay,
            'dewasa' => $jmDewasa,
            'anak' => $jmAnak
        ];
        file_put_contents("task_{$i}.json", json_encode($taskData));
        echo "{$Hijau}Konfigurasi Tab $i Tersimpan!{$Putih}\n";
    }

    // Step 2: Execution Loop
    echo "\n{$Hijau}Memulai $tabCount Tab secara paralel...{$Putih}\n";
    for ($i = 1; $i <= $tabCount; $i++) {
        $cmd = "php gds.php --task=$i --tab=$i > bot_log_{$i}.txt &";
        exec($cmd);
        echo "Started Tab $i (Log: bot_log_{$i}.txt)\n";
    }
    echo "\nSemua tab berjalan di background. Cek log file untuk monitor.\n";
    exit;
}





// Worker Mode Bypass Logic
if ($isWorker) {
    // Load Configuration
    $taskConfig = json_decode(file_get_contents("task_{$taskId}.json"), true);
    $selectedTrain = $taskConfig['train'];
    $passengers = $taskConfig['passengers'];
    $passengers = $taskConfig['passengers'];
    $delay = $taskConfig['delay'];

    // Legacy Support: If delay > 60, assume it was in ms and convert to seconds
    if ($delay > 60) {
        $delay = $delay / 1000;
    }

    $jmDewasa = $taskConfig['dewasa'];
    $jmAnak = $taskConfig['anak'];
    
    // Map JSON back to variables expected by spam loop
    $json = $selectedTrain;
    
    // Passenger Files Generation (Worker specific)
    $dwasa_str = "";
    foreach($passengers['adult'] as $idx => $p) {
        $dwasa_str .= "dataPassenger[adult][$idx][name]={$p['name']}&dataPassenger[adult][$idx][identity]={$p['identity']}&dataPassenger[adult][$idx][saveMember]=0&dataPassenger[adult][$idx][idType]=KTP&";
    }
    $anakk_str = "";
    if(isset($passengers['infant'])) {
       foreach($passengers['infant'] as $idx => $p) {
            $anakk_str .= "dataPassenger[infant][$idx][name]={$p['name']}&dataPassenger[infant][$idx][identity]={$p['identity']}&dataPassenger[infant][$idx][saveMember]=0&dataPassenger[infant][$idx][idType]=KTP&";
       }
    }
    
    $dwasa = $dwasa_str;
    $anakk = $anakk_str;
    
    // Ensure Session
    $cookie = @file_get_contents("lastcookie_1"); // Workers share Tab 1 cookie
    
    // Jump to Spam Loop
    goto start_spam;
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
echo "{$Putih}Jeda Spam (detik)       :: $Kuning";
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
$anakk = @file_get_contents("{$tab}anak.txt") ?? ''; // Suppress error if file doesn't exist



start_spam:
//startbot

echo "{$Putih}[".date("H:i:s")."] info  : pemesan $Hijau$nmPemesan$Putih | $Hijau$hpPemesan$Putih\n\n";

for($spam = 1; $spam >= 1; $spam++){

    if($spam % 9 == 0){
	    $nmPemesan = Fungsi::nama();
	    $hpPemesan = "081".rand(100000000,999999999);
	    echo "$Putih\n[".date("H:i:s")."] info  : pemesan $Hijau$nmPemesan$Putih | $Hijau$hpPemesan$Putih\n\n";
    }

    if($delay > 0) usleep((int)($delay * 1000000)); // delay in microseconds (converted from seconds)

    $payload = "dataSchedule[0][11]=true&dataSchedule[0][ORG]=$ORG&dataSchedule[0][DES]=$DES&dataSchedule[0][VENDOR]=$VENDOR&dataSchedule[0][TRANSPORTER_ID]=$TRANSPORTER_ID&dataSchedule[0][DEP_DATETIME]=$DEP_DATETIME&dataSchedule[0][ARV_DATETIME]=$ARV_DATETIME&dataSchedule[0][DEP_DATE]=$DEP_DATE&dataSchedule[0][ARV_DATE]=$ARV_DATE&dataSchedule[0][CLASS]=$CLASS&dataSchedule[0][TRANSPORTER_NO]=$TRANSPORTER_NO&dataSchedule[0][TRANSPORTER_NAME]=$TRANSPORTER_NAME&dataSchedule[0][SUBCLASS]=$SUBCLASS&dataSchedule[0][ADULT_FARE]=$ADULT_FARE&dataSchedule[0][ADULT_DISCOUNT]=$ADULT_DISCOUNT&dataSchedule[0][CHILD_FARE]=$CHILD_FARE&dataSchedule[0][CHILD_DISCOUNT]=$CHILD_DISCOUNT&dataSchedule[0][INFANT_FARE]=$INFANT_FARE&dataSchedule[0][INFANT_DISCOUNT]=$INFANT_DISCOUNT&dataSchedule[0][AVB]=$AVB&dataSchedule[0][EXCEED_BOOKING_TIME]=$EXCEED_BOOKING_TIME&dataSchedule[0][PROP_SCHEDULE_ID]=$PROP_SCHEDULE_ID&dataSchedule[0][CLASS_ID]=$CLASS_ID&dataSchedule[0][ORG_ID]=$ORG_ID&dataSchedule[0][DES_ID]=$DES_ID&dataSchedule[0][TRIP_ID]=$TRIP_ID&dataSchedule[0][TRIP_DATE]=$TRIP_DATE&dataSchedule[0][DEP_DATE_2]=$DEP_DATE_2&dataCaller[title]=Mr.&dataCaller[name]=$nmPemesan&dataCaller[phone]=$hpPemesan&dataCaller[email]=$emPemesan&dataCaller[saveMember]=0&$dwasa\n$anakk\ncaptchaResponse=6LeZfY0UAAAAAJx9ydrLBlRh-NjlWNxFntsWjPus";

    $payload = str_replace(PHP_EOL, null, $payload);

	$order = Fungsi::curl2(headers(true,$cookie),"$host/transaction/booking-rail/insert-booking",false,customUrlEncode($payload));
	$code = isset(Fungsi::parse($order)['code']) ? Fungsi::parse($order)['code'] : null;
	$available = Fungsi::parse($order)['errStr'];
	if($available == 'No Seat Available'){
		echo "{$Putih}[".date("H:i:s")."] status:$Merah Tidak ada kursi tersedia,mengulang spam$Putih\n";
		sleep(1); // Default wait 1s if full
		continue;
	}elseif(strpos($order, "Maximum booking per minute reached") !== false){
        echo "{$Putih}[".date("H:i:s")."] status:$Kuning Rate Limit Server! Cooling down 10s...$Putih\n";
        sleep(10);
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

function getCsrfToken() {
    global $host;
    $response = Fungsi::curl(headers(false), "$host/login", false);
    $head = base64_decode($response['head']);
    $body = base64_decode($response['body']);
    
    $cookie = @Fungsi::explo("Set-Cookie: GDS=",";",$head);
    $csrf = @Fungsi::explo('name="csrf-token" content="','"',$body);
    
    return ['cookie' => $cookie, 'token' => $csrf];
}

function headers($xml = 0,$cookie = 0,$csrf = 0){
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
    if($csrf){
        $headers[] = "X-CSRF-Token: $csrf";
    }

	return $headers;
}
function signin($username,$password){
	global $Putih,$Hijau,$Merah,$Kuning,$tab;
	global $host;

    // Get CSRF Token first
    $csrfData = getCsrfToken();
    $csrfToken = $csrfData['token'];
    $initialCookie = $csrfData['cookie'];

	$request = Fungsi::curl(headers(true,$initialCookie,$csrfToken),"$host/login/login",false,"username=$username&password=$password");
	$head = base64_decode($request['head']);
	$body = base64_decode($request['body']);
	$parsedBody = Fungsi::parse($body);
	
	// Extract cookie from the response (update if changed)
	$cookie = @Fungsi::explo("Set-Cookie: GDS=",";",$head);
    if(!$cookie) $cookie = $initialCookie;
	
	if(isset($parsedBody['errNum']) && $parsedBody['errNum'] == 999) {
		echo "{$Kuning}OTP Diperlukan! Cek email/HP anda.{$Putih}\n";
		$otpCode = readline("Masukkan Kode OTP: ");
		
		// Use the cookie from the first response for the OTP request
		$reqOtp = Fungsi::curl(headers(true, $cookie, $csrfToken),"$host/login/check-otp",false,"username=$username&password=$password&otp=$otpCode");
		$head = base64_decode($reqOtp['head']);
		$body = base64_decode($reqOtp['body']);
		$parsedBody = Fungsi::parse($body);
		
		// Update cookie if a new one is set
		$newCookie = @Fungsi::explo("Set-Cookie: GDS=",";",$head);
		if($newCookie) $cookie = $newCookie;
	}

	// Extract User ID if available, otherwise default if successful
	$userId = @$parsedBody['result']['USER_ID'];
	$errNum = $parsedBody['errNum'] ?? -1;
	
	// If errNum is 0, it's a success regardless of USER_ID presence
	if($errNum !== 0 && $userId == null){
		echo "{$Putih}login error,log => ".$Merah.json_encode($parsedBody).$Putih.PHP_EOL;
		exit;
	}
	
	if ($userId == null) $userId = "Authenticated (OTP)";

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