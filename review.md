view-source:https://tiket-fastpay.bmsecure.id/index.php/kereta/review_booking_kereta

<meta http-equiv="Content-Type" content="text/html; charset=UTF-8">

<!-- Meta, title, CSS, favicons, etc. -->
<meta charset="utf-8">
<meta http-equiv="X-UA-Compatible" content="IE=edge">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Fastpay</title>
<link rel="shortcut icon" href="https://www.fastpay.co.id/assets/images/ico/icon.jpg" />

<!-- Bootstrap -->
<link href="https://tiket-fastpay.bmsecure.id/assets/vendors/bootstrap/dist/css/bootstrap.min.css" rel="stylesheet">
<!-- Font Awesome -->
<link href="https://tiket-fastpay.bmsecure.id/assets/vendors/font-awesome/css/font-awesome.min.css" rel="stylesheet">
<!-- NProgress -->
<link href="https://tiket-fastpay.bmsecure.id/assets/vendors/nprogress/nprogress.css" rel="stylesheet">
<!-- Ion.RangeSlider -->
<link href="https://tiket-fastpay.bmsecure.id/assets/vendors/normalize-css/normalize.css" rel="stylesheet">
<!-- datepicker -->
<link href="https://tiket-fastpay.bmsecure.id/assets/css/jquery.datePicker.css" rel="stylesheet">  
<link href="https://tiket-fastpay.bmsecure.id/assets/css/timepicker.css" rel="stylesheet">  
<!-- Select2 -->
<link href="https://tiket-fastpay.bmsecure.id/assets/vendors/select2/dist/css/select2.min.css" rel="stylesheet">   
<!-- Custom Theme Style -->
<link href="https://tiket-fastpay.bmsecure.id/assets/build/css/custom.css?v=6" rel="stylesheet">   
<link href="https://tiket-fastpay.bmsecure.id/assets/build/css/custom2018.css?v=7.2" rel="stylesheet">

<link href="https://tiket-fastpay.bmsecure.id/assets/css/jquery-ui.css" rel="stylesheet">

<!-- Tiket DLU CSS -->
<link href="https://tiket-fastpay.bmsecure.id/assets/css/tiket-kapal-dlu.css" rel="stylesheet">
<link href="https://tiket-fastpay.bmsecure.id/assets/css/tiket-kapal-feri.css?v=1.0.0" rel="stylesheet">

<script src="https://tiket-fastpay.bmsecure.id/assets/vendors/jquery/dist/jquery.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/jquery-ui.js"></script>
<!-- NProgress -->
<script src="https://tiket-fastpay.bmsecure.id/assets/vendors/nprogress/nprogress.js"></script>

<link href="https://tiket-fastpay.bmsecure.id/assets/css/mycustom.css?v=1" rel="stylesheet">  
<link href="https://tiket-fastpay.bmsecure.id/assets/vendors/malihu-custom-scrollbar-plugin/jquery.mCustomScrollbar.min.css" rel="stylesheet"/>

<script src="https://tiket-fastpay.bmsecure.id/assets/vendors/malihu-custom-scrollbar-plugin/jquery.mCustomScrollbar.concat.min.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/jquery.timepicker.js"></script>
<style>
    /* .modal{display:none;position:fixed;z-index:1;padding-top:100px;left:0;top:0;width:100%;height:100%;}
    .modal-content{background-color:#fefefe;margin:auto;padding:20px;border:1px solid #888;border-radius:5px;border-top:4px solid #1D8ECC}
    .close{color:#aaa;float:right;font-size:28px;font-weight:700}
    .close:focus,.close:hover{color:#000;text-decoration:none;cursor:pointer} */
</style>

<script type="text/javascript">
    function findBootstrapEnvironment() {
        var envs = ['xs', 'sm', 'md', 'lg'];

        var $el = $('<div>');
        $el.appendTo($('body'));

        for (var i = envs.length - 1; i >= 0; i--) {
            var env = envs[i];

            $el.addClass('hidden-' + env);
            if ($el.is(':hidden')) {
                $el.remove();
                return env;
            }
        }
    }
    function getDeviceView(module) {

        var size = findBootstrapEnvironment();
        var isMobile = false;
        if (size == "xs") {
            var a = "";
            switch (module) {
                case "train":
                    a = "#frm_cari_jadwal_kereta";
                    isMobile = true;
                    break;
                case "flight":
                    a = "#submit_form_schedule";
                    $('.ol-list').attr("style", "padding-left: 10px; padding-right: 10px; column-count: 1;")
                    $('.div-list-origin').attr("style", "padding: 0px; width: unset !important; background: rgb(105, 210, 231); display: none; position:inherit;");
                    $('.div-list-destination').attr("style", "padding: 0px; width: unset !important; background: rgb(105, 210, 231); display: none; position:inherit;");
                    $('.x_content #search_city_from').removeClass("input-list-origin");
                    $('.x_content #search_city_to').removeClass("input-list-destination");
                    $('.x_content #search_city_from').attr("data-toggle", "modal");
                    $('.x_content #search_city_from').attr("data-target", "#flight-origin");
                    $('.x_content #search_city_to').attr("data-toggle", "modal");
                    $('.x_content #search_city_to').attr("data-target", "#flight-destination");
                    isMobile = true;
                    break;
                default:
                    isMobile = true;
                    break;
                    

            }
            var address_page = $(a).attr('action');

            $(a).attr('action', address_page + "?device=mobile");
        }
        if (size != "xs") {
            var a = "";
            switch (module) {
                case "train":
                    a = "#frm_cari_jadwal_kereta";
                    isMobile = false;
                    break;
                case "flight":
                    $('.x_content #search_city_from').addClass("input-list-origin");
                    $('.x_content #search_city_to').addClass("input-list-destination");
                    isMobile = false;
                    break;
                default:
                    isMobile = false;
                    break;

            }
        }
        
        return isMobile;
    }
    function goTo(id) {
        
        var elmnt = document.getElementById(id);
        elmnt.scrollIntoView({ block: 'end',  behavior: 'smooth' });
        $('.collapse').collapse('hide');
    }
    function loading(type){
        switch (type){
            case 1:
            if (getDeviceView()){
                $.blockUI({
                    message: '<img  style="position:relative !important; width: 100%;"  id="img-spinner" src="https://tiket-fastpay.bmsecure.id/asset/images/spiner.gif" alt="Loading"/>', 
                    overlayCSS: {
                         backgroundColor: '#000',
                        opacity: .5
                    }
                });
            }else{
                $.blockUI({
                message: '<img  id="img-spinner" src="https://tiket-fastpay.bmsecure.id/static/fastravel/images/ajax_loader.gif" alt="Loading"/>', 
                overlayCSS: {
                     backgroundColor: '#000',
                    opacity: .5
                }
            });
            }
            break;
            default:
                $.blockUI({
                message: '<img style="position:relative !important width: 100%;"  id="img-spinner" src="https://tiket-fastpay.bmsecure.id/assets/images/loader-img.gif" alt="Loading"/>',
                overlayCSS: {
                    opacity: .1
                }
            });
            break;
        }
        return;
    }
</script>
<script type="text/javascript">
    var data_url_get_enkrip = JSON.parse('[]');
    function get_data_enkripsi(k, kode, submit_name)
    {
        if (k > 0)
        {
            $.ajax({
                url: data_url_get_enkrip[k - 1].url_get_enkrip,
                type: "GET",
                success: function (msg)
                {
                    data_url_get_enkrip[k - 1].enkripsi = msg;
                    get_data_enkripsi(k - 1, kode, submit_name);
                },
                error: function (msg)
                {
                    data_url_get_enkrip[k - 1].enkripsi = "";
                    get_data_enkripsi(k - 1, kode, submit_name);
                }
            });
        } else
        {
            if (kode != "")
            {
                kode = "_" + kode;
            }
            //alert(data_url_get_enkrip + kode);
            //alert(JSON.stringify(data_url_get_enkrip));
            //console.log(JSON.stringify(data_url_get_enkrip));
            $("#data_url_get_enkrip" + kode).val(JSON.stringify(data_url_get_enkrip));
            $('#' + submit_name).submit();
        }
    }
</script>
</head>
<body class="nav-md">
    <div class="is-loading"></div>
    <div class="container body">
        <div class="main_container">        
            <div class="col-md-3 left_col">
    <div class="left_col">

        <div class="navbar nav_title" style="border: 0;background: #22A7F0;">
          <!--<a href="<?//php echo base_url('home')?>" class="site_title"><i class="fa fa-paw"></i> <span>Fastravel.co.id</span></a>-->
            <a href="https://tiket-fastpay.bmsecure.id/" class="site_title">
                                    <img src="https://www.fastpay.co.id/assets/images/logo-fastpay/fastpay.png" style="width: 76%;margin-left: 12px;padding: 0 15px;">
                            </a>
        </div>
        <div class = "clearfix"></div>
        <!--
        servername
        tiket-fastpay.bmsecure.id         -->
                <div id="sidebar-menu" class="main_menu_side hidden-print main_menu">
            <div class="menu_section">
                <h3><br>Menu</h3>
                <ul class="nav side-menu">
                    <li id="menuinfo"><a href="https://tiket-fastpay.bmsecure.id/info"><i class="fa fa-info-circle"></i> Info & Promo </a></li>
                    <li id="menuhome" ><a href="https://tiket-fastpay.bmsecure.id/pesawat"><i class="fa fa-plane"></i> Pesawat </a></li>
                    <li id="menukereta"><a href="https://tiket-fastpay.bmsecure.id/kereta"><i class="fa fa-train"></i> Kereta Api </a></li>
                    <li id="menukeretamasal" style="display:none;"><a href="https://tiket-fastpay.bmsecure.id/kereta_async"><i class="fa fa-train"></i> Kereta Api Masal </a></li>
                    <li id="menupelni"><a href="https://tiket-fastpay.bmsecure.id/kapal"><i class="fa fa-ship"></i> Kapal Laut-PELNI </a></li>
                    <li id="menudlu"><a><i class="fa fa fa-ship"></i> Kapal Laut - DLU <span class="fa fa-chevron-down"></span></a>
                        <ul class="nav child_menu">
                            <li id="menudlupesan"><a href="https://tiket-fastpay.bmsecure.id/kapal_dlu">Pesan Tiket</a></li>
                            <li id="menudludaftar"><a href="https://tiket-fastpay.bmsecure.id/kapal_dlu/daftar_pesanan">Booking Saya</a></li>
                        </ul>
                    </li>
                    <li id="menuasdp"><a><i class="fa fa fa-ship"></i> Kapal Feri <span class="fa fa-chevron-down"></span></a>
                        <ul class="nav child_menu">
                            <li id="menuasdppesan"><a href="https://tiket-fastpay.bmsecure.id/kapal_feri">Pesan Tiket</a></li>
                            <li id="menuasdpdaftar"><a href="https://tiket-fastpay.bmsecure.id/kapal_feri/daftar_pesanan">Booking Saya</a></li>
                        </ul>
                    </li>
                    <!--li id="menutravel"><a href="https://tiket-fastpay.bmsecure.id/travel"><i class="fa fa-bus"></i> Travel </a></li>-->
                    <!--<li id="menubus"><a href="https://tiket-fastpay.bmsecure.id/bus"><i class="fa fa-bus"></i> Bus </a></li> -->
                    <li id="menurailink" style="display: none;"><a href="https://tiket-fastpay.bmsecure.id/railink"><i class="fa fa-train"></i> Railink </a></li>
                    <li id="menupaymentgateway"><a><i class="fa fa fa-ticket"></i> Pembayaran Booking Online <span class="fa fa-chevron-down"></span></a>
                        <ul class="nav child_menu">
                            <!--<li id="menupembayarankaionline"><a href="#">Tiket KAI Online, </a></li>-->
                            <li id="menupembayaranpelni"><a href="https://tiket-fastpay.bmsecure.id/kapal/check_code_booking">Tiket Pelni</a></li>
                            <li id="menupembayarankereta"><a href="https://tiket-fastpay.bmsecure.id/kereta/cek_online_kereta">Tiket Kereta</a></li>
                        </ul>
                    </li>
                    <li id="menulaporans"><a href="https://tiket-fastpay.bmsecure.id/pax"><i class="fa fa-users"></i>Data Penumpang</a></li>
                    <li id="menupaymentgateway"><a href="https://tiket-fastpay.bmsecure.id/admin/deposit"><i class="fa fa-money"></i>Deposit</a></li>
                    <li id="menulaporan"><a><i class="fa fa fa-list-ul"></i> Laporan <span class="fa fa-chevron-down"></span></a>
                        <ul class="nav child_menu">
                            <li id="transaksi"><a href="https://tiket-fastpay.bmsecure.id/laporan/transaksi">Transaksi All</a></li>
                            <li id="komisitiketpesawat"><a href="https://tiket-fastpay.bmsecure.id/pesawat/komisi_pesawat">Komisi Tiket Pesawat</a></li>
                            <li id="mutasisaldo"><a href="https://tiket-fastpay.bmsecure.id/laporan/mutasi_saldo">Mutasi Saldo</a></li>
                            <li id="bonusdankomisi"><a href="https://tiket-fastpay.bmsecure.id/laporan/bonus_dan_komisi" style="display: none;">Bonus & Komisi</a></li>
                            <li id="resumetransaksi"><a href="https://tiket-fastpay.bmsecure.id/laporan/resume_transaksi">Resume Transaksi</a></li>
                        </ul>
                    </li>
                    <li id="menuadmin"><a><i class="fa fa-cog"></i> Admin <span class="fa fa-chevron-down"></span></a>
                        <ul class="nav child_menu">
                            <li id="menucek-kode-booking"><a href="https://tiket-fastpay.bmsecure.id/pesawat/check_code_booking">Cek Kode Booking Pesawat</a></li>
                            <li id="menucek-kode-booking"><a href="https://tiket-fastpay.bmsecure.id/kereta/check_code_booking">Cek Kode Booking Kereta</a></li>
                            <li id="menucetak-ulang"><a href="https://tiket-fastpay.bmsecure.id/admin/cetak_ulang">Cetak Ulang</a></li>
                            <li id="menusetting-fee-pesawat"><a href="https://tiket-fastpay.bmsecure.id/pesawat/fee">Setting Fee Pesawat</a></li>
                            <li id="menurefund-pesawat"><a href="https://tiket-fastpay.bmsecure.id/pesawat/refund_pesawat">Refund Pesawat</a></li>
                            <!--      <li id="menuinfo-promo"><a href="#">Informasi Promo</a></li>
                                    <li id="menusyarat-ketentuan"><a href="#">Syarat & Ketentuan</a></li>        -->
                        </ul>
                    </li>
                    <li id="menupelni" class="visible-xs"><a  href="https://support.fastpay.co.id:4434/phplive/phplive.php?d=0&amp;onpage=livechatimagelink&amp;title=Live+Chat+Image+Link" target="_blank" data-toggle="tooltip"><i class="fa fa-phone" data-original-title="Live Chat"></i> Bantuan</a></li>
                    <li id="menupelni" class="visible-xs visible-sm"><a href="https://tiket-fastpay.bmsecure.id/admin/signout"><i class="fa fa fa-sign-out"></i> LOGOUT </a></li>
                </ul>
            </div>
        </div>
        <!-- /sidebar menu -->

    </div>

</div>
<style>
    .mCSB_dragger_bar{background: orange !important;width: 6px !important;}
    .nav.side-menu > li.current-page, .nav.side-menu > li.active {
        border-right: 5px solid #22A7F0;
    }
    .umroh-icon {
        background:url('https://tiket-fastpay.bmsecure.id/assets/images/umroh.png')  center no-repeat;
        height: 16px;
        opacity: 0.8 !important;
        position: relative;
        top: 3px;
    }
    .site_title{height: 60px;background: white !important;padding-top: 11px;border-bottom: 1px solid #D1DAE4;}
    li#menulaporans.current-page .fa {
        color: white;
        border: 2px solid white;
    }
    li#menulaporans .fa {
        color: orange;
        border: 2px solid orange;
        padding: 2px;
        margin-right: 6px;
        border-radius: 5px;
    }
</style>
<script type="text/javascript">
    function do_init_umrah() {
        jQuery.blockUI({message: '<h4>Inisialisasi Data Umrah </h4><br><img id="img-spinner" src="https://tiket-fastpay.bmsecure.id/static/fastravel/images/ajax_loader.gif" alt="Loading"/><br><br>', overlayCSS: {opacity: .0}});
//        console.log("");
        var token_umrah_empty = "1";
//        console.log(token_umrah_empty);
        var environment = 'production';
        if (token_umrah_empty == "1") {
            if (environment == 'development' || environment == 'sa_fastravel' || environment === 'production') {
                var data_to_post = {};
                set_umrah_token(data_to_post);
            } else {
                fill_data_enkripsi_umrah(data_url_get_enkrip.length);
            }
        }
    }
    function fill_data_enkripsi_umrah(k) {
        if (k > 0) {
            $.ajax({
                url: data_url_get_enkrip[k - 1].url_get_enkrip,
                type: "POST",
                success: function (msg) {
                    data_url_get_enkrip[k - 1].enkripsi = msg;
                    fill_data_enkripsi_umrah(k - 1);
                },
                error: function (msg) {
                    data_url_get_enkrip[k - 1].enkripsi = "";
                    fill_data_enkripsi_umrah(k - 1);
                }
            });
        } else {
            var data_to_post = {
                'data_url_get_enkrip': JSON.stringify(data_url_get_enkrip)
            }
            set_umrah_token(data_to_post);
        }
    }
    function set_umrah_token(post_data) {
        $.ajax({
            url: "https://tiket-fastpay.bmsecure.id/index.php/umrah/set_umrah_token",
            type: "POST",
            data: post_data,
            success: function (msg) {
//                $.unblockUI();
                location.href = "https://tiket-fastpay.bmsecure.id/index.php/umrah/cari";
            },
            error: function (msg) {
                $.unblockUI();
            }
        });
    }
</script>
        
            <!-- top navigation -->

<nav class="top_nav">
    <div class="container-fluid">
        <div class="navbar-header">
            <button type="button" class="navbar-toggle collapsed none" data-toggle="collapse" data-target="#bs-example-navbar-collapse-1" aria-expanded="false"> <span class="sr-only">Toggle navigation</span> <span class="icon-bar"></span> <span class="icon-bar"></span> <span class="icon-bar"></span> </button> 
            <div class="nav toggle hidden-xs hidden-sm">
                <a id="menu_toggle" class=""><i class="white fa fa-bars"></i></a>

            </div>
            <div class="nav toggle visible-xs visible-sm">

                <a id="" class="" data-keyboard="true" data-backdrop="static" data-toggle="modal" data-target="#FTModal" ><i class="white fa fa-bars"></i></a>

            </div>

            <p class="navbar-text">
                <i class="fa fa-user"></i> FA129733 | Saldo <b>Rp.6.010                            </p>
        </div>
        <div class="navbar-collapse collapse hidden-xs" id="bs-example-navbar-collapse-1" aria-expanded="false" style="height: 1px;">

            <ul class="nav navbar-nav">
                <li><a href="https://tiket-fastpay.bmsecure.id/pesawat/check_code_booking" class="btn btn-default btn-md btn-rounded" style="margin-left:49px;" data-toggle="tooltip" data-placement="bottom" title="" data-original-title="Cek Kode Booking Pesawat"> <i class="fa fa-plane blue"></i></a></li>
                <li><a href="https://tiket-fastpay.bmsecure.id/kereta/check_code_booking" class="btn btn-default btn-md btn-rounded" data-toggle="tooltip" data-placement="bottom" title="" data-original-title="Cek Kode Booking Kereta"> <i class="fa fa-train blue"></i></a></li>
                <li><a href="https://tiket-fastpay.bmsecure.id/admin/cetak_ulang" class="btn btn-default btn-md btn-rounded" data-toggle="tooltip" data-placement="bottom" title="" data-original-title="Cetak Ulang"> <i class="fa fa-print blue"></i></a></li>
                <li><a href="https://lc-fastpay.fastpay.co.id/phplive/phplive.php" target="_blank" data-toggle="tooltip" class="btn btn-default btn-md btn-rounded livechat" data-placement="bottom" title="" data-original-title="Live Chat">Bantuan</a></li>
                <li>
                </li>
            </ul>
            <ul class="nav navbar-nav pull-right  hidden-xs hidden-sm" style="display: inline-flex;">
                <!-- data-original-title="Tambahkan Komisi Tiket Pesawat anda disini, Komisi tambahan 100% jadi milik anda" -->
                <li><a href="https://tiket-fastpay.bmsecure.id/pesawat/fee" class="btn btn-default btn-md btn-rounded livechat fee_flight" style="color:#fff !important" data-toggle="tooltip" data-placement="bottom" title="" >Setting Fee Pesawat <img class="wd_icon" src="https://tiket-fastpay.bmsecure.id//assets/images/fee_button.png"/></a></li>
                <li id="currTime" class="time_lapse">Waktu login anda <br><strong>60 Menit 0 Detik</strong></li>
                <li style="clear:both;"><a href="https://tiket-fastpay.bmsecure.id/admin/signout" class="btn btn-default btn-md btn-rounded" data-toggle="tooltip" data-placement="bottom" title="" data-original-title="Keluar"> <i class="fa fa fa-sign-out blue"></i></a></li>
            </ul>
        </div>
    </div>

</nav>
<!-- /top navigation -->
<style>
        .welcometext {
            margin-left: 30px !important;
        }
</style>
<style>
    .force-none{
        display: none !important;
        visibility: hidden;
    }
    .time_lapse{
        margin-top: 3px;
        margin-left: 25px;
    }
    /*START CREATED BY TEAM SBF*/
    .navbar-nav{
        padding: 0 5px 0 10px;
        margin-top: 5px;
    }
    .navbar-toggle .icon-bar{
        background: #fff;
    }
    .x_title h2 {
        margin: 5px 0 6px;
        float: left;
        display: block;
        text-overflow: ellipsis;
        overflow: visible;
        white-space: nowrap; 
    }
    .fee_flight{
        background: #fda82c;
        border-radius: 32px;
    }
    .fee_flight:hover{
        background: #ffb343 !important;
    }
    .wd_icon{
        width: 20%
    }
   
    @media (min-width: 768px){
        p.navbar-text{
            margin-top: 18px;
            font-size: 15px;
                            margin-left: 12%;
                    }
    }
   
    @media only screen and (min-width: 320px) and (max-width: 479px){
        p.navbar-text.navbar-footer{
            font-size: 16px;
            text-align: right;
            font-weight:200;
            margin: 0;
        }
        p.navbar-text{
            font-size: 16px;
            font-weight: bold;
            margin-top: 18px;
            text-align: right;
            margin-right: 15px;
        }
    }

    @media only screen and (min-width: 480px) and (max-width: 767px){
        p.navbar-text.navbar-footer{
            font-size: 16px;
            text-align: right;
            font-weight:200;
            margin: 0;
        }
        p.navbar-text{
            font-size: 16px;
            font-weight: bold;
            margin-top: 18px;
            text-align: right;
            margin-right: 15px;
        }
    }

    @media only screen and (min-width: 768px) and (max-width: 991px){
       p.navbar-text{
            margin-top: 18px;
            font-size: 15px;
                            margin-left: 40px;
                   }
    }

    @media only screen and (min-width: 992px) and (max-width: 1256px){
        p.navbar-text{
            margin-top: 18px;
            font-size: 15px;
                            margin-left: 45px;
                    }
    }

    @media only screen and (min-width: 1257px) and (max-width: 1329px){
       p.navbar-text{
            margin-top: 18px;
            font-size: 15px;
                            margin-left: 40px;
                   }
    }
    @media only screen and (min-width: 1330px) and (max-width: 1999px){
       p.navbar-text{ }
    }

    .top_nav{
        background: #14b0ee;
        color: #fff;
    }
    .top_nav > .container-fluid > .navbar-header{
        background: transparent;
    }
    .navbar-toggle{
        background: #14b0ee;
        border: 1px solid white !important;
    }
    .navbar-nav .navbar-toggle .icon-bar {
        background-color: #fff !important;
    }
    /*END CREATED BY TEAM SBF*/

    .nav .livechat{
        font-size: 0.93em;
        font-weight: bold;
        color: #3498DB;
        padding: 4px;
    }
    .top_nav .navbar-right {
        margin: 0;
        width: 95%;
        float: right;
    }
    .toggle{
        width: 5%;
    }
    .welcomefa{
        padding: 5px 0px;
    }
    a#info_poin {
        color: red;
    }
    .welcometext {
        margin-left: 30px !important;
    }

</style>
<script type="text/javascript">
    var id_produk_pax = "";
    function confirm_logout() {
        var url_logout = "http://127.0.0.1:" + "" + "/?act=LOGOUT";

        jQuery.ajax({
            type: "GET",
            url: url_logout,
            success: function (msg) {
                location.href = 'https://tiket-fastpay.bmsecure.id/index.php/admin/logout';
            },
            error: function (xhr, textStatus, errorThrown) {
            }
        });
    }
    function padlength(what) {
        var output = (what.toString().length == 1) ? "0" + what : what
        return output
    }
    function getTimeRemaining(endtime) {
        var t = Date.parse(endtime) - Date.parse(new Date());
        var seconds = Math.floor((t / 1000) % 60);
        var minutes = Math.floor((t / 1000 / 60) % 60);
        var hours = Math.floor((t / (1000 * 60 * 60)) % 24);
        var days = Math.floor(t / (1000 * 60 * 60 * 24));
        return {
            'total': t,
            'days': days,
            'hours': hours,
            'minutes': minutes,
            'seconds': seconds
        };
    }
    function initializeClock(id, endtime) {
        var clock = document.getElementById(id);
        var timeinterval = setInterval(function () {
            var t = getTimeRemaining(endtime);
            clock.innerHTML = "Waktu login anda <br><strong>" + padlength(t.minutes) + " Menit " + padlength(t.seconds) + " Detik</strong>";
            if (t.total <= 0) {
                clearInterval(timeinterval);
                location.href = "https://tiket-fastpay.bmsecure.id/index.php/admin/logout";
            }
        }, 1000);
    }
    var now = new Date();
    var deadline = new Date();
    deadline.setSeconds(now.getSeconds() + 3600);
    initializeClock('currTime', deadline);

</script>
<style>
    .x_content h4 {
        font-size: 14px;
        font-weight: 600;
    }
</style>
<link href="https://tiket-fastpay.bmsecure.id/assets/css/seat-custom.css" rel="stylesheet">
<script type="text/javascript" src="https://tiket-fastpay.bmsecure.id/assets/js/jquery.seat-charts.js"></script>

<!-- page content -->
<div class="right_col" role="main">
    <div class="">
        <div class="row">
            <div class="col-md-12 col-sm-12 col-xs-12">
                <div id="wizard" class="form_wizard wizard_horizontal">
                    <ul class="wizard_steps">
                        <li>
                            <a>
                                <span class="step_no backorange">1</span>
                                <span class="step_descr">
                                    Isi Data Penumpang
                                </span>
                            </a>
                        </li>
                        <li>
                            <a>
                                <span class="step_no backorange">2</span>
                                <span class="step_descr">
                                    Review Pemesanan
                                </span>
                            </a>
                        </li>
                        <li>
                            <a>
                                <span class="step_no">3</span>
                                <span class="step_descr">
                                    Pemesanan Selesai
                                </span>
                            </a>
                        </li>
                    </ul>
                </div>
            </div>
        </div>
        <div class="clearfix"></div>
        <form action="https://tiket-fastpay.bmsecure.id/index.php/kereta/payment" method="post" name="frm_review_boking" id="frm_review_boking">
            <input type="hidden" name="txt_origination" id="txt_origination" value="">
            <input type="hidden" name="txt_destination_booking" id="txt_destination_booking" value="">
            <input type="hidden" name="txt_departure_date" id="txt_departure_date" value="">
            <input type="hidden" name="txt_departure_time" id="txt_departure_time" value="">
            <input type="hidden" name="txt_arrival_time" id="txt_arrival_time" value="">
            <input type="hidden" name="txt_origination_name" id="txt_origination_name" value="">
            <input type="hidden" name="txt_destination_name" id="txt_destination_name" value="">

            <input type="hidden" name="txt_train_no" id="txt_train_no" value="">
            <input type="hidden" name="txt_train_name" id="txt_train_name" value="">
            <input type="hidden" name="txt_train_class" id="txt_train_class" value="">
            <input type="hidden" name="txt_train_subclass" id="txt_train_subclass" value="">

            <input type="hidden" name="txt_adult_count" id="txt_adult_count" value="">
            <input type="hidden" name="txt_child_count" id="txt_child_count" value="">
            <input type="hidden" name="txt_infant_count" id="txt_infant_count" value="">

            <input type="hidden" name="txt_harga_dewasa" id="txt_harga_dewasa" value="">
            <input type="hidden" name="txt_harga_anak" id="txt_harga_anak" value="">
            <input type="hidden" name="txt_harga_bayi" id="txt_harga_bayi" value="">

            <input type="hidden" name="txt_nama_pemesan" id="txt_nama_pemesan" value="">
            <input type="hidden" name="txt_email_pemesan" id="txt_email_pemesan" value="">
            <input type="hidden" name="txt_hp_pemesan" id="txt_hp_pemesan" value="">
            <input type="hidden" name="txt_id_pemesan" id="txt_id_pemesan" value="">

            <input type="hidden" name="txt_normal_sales" id="txt_normal_sales" value="">
            <input type="hidden" name="txt_extra_fee" id="txt_extra_fee" value="">
            <input type="hidden" name="txt_book_balance" id="txt_book_balance" value="">
            <input type="hidden" name="txt_discount" id="txt_discount" value="">
            <input type="hidden" name="txt_total_sales" id="txt_total_sales" value="">
            <input type="hidden" name="txt_balance" id="txt_balance" value="">
            <input type="hidden" name="txt_fee" id="txt_fee" value="">
            <input type="hidden" name="txt_reff_id" id="txt_reff_id" value="">

            <input type="hidden" name="txt_data_penumpang" id="txt_data_penumpang" value='null'>

            <input type="hidden" name="txt_nama_penumpang" id="txt_nama_penumpang" value=''>
            <input type="hidden" name="txt_id_penumpang" id="txt_id_penumpang" value=''>
            <input type="hidden" name="txt_hp_penumpang" id="txt_hp_penumpang" value=''>
            <input type="hidden" name="txt_tgl_lahir_penumpang" id="txt_tgl_lahir_penumpang" value=''>
            <input type="hidden" name="txt_kelas_penumpang" id="txt_kelas_penumpang" value=''>
            <input type="hidden" name="txt_gerbong_penumpang" id="txt_gerbong_penumpang" value=''>
            <input type="hidden" name="txt_no_kursi_penumpang" id="txt_no_kursi_penumpang" value=''>
            <input type="hidden" name="txt_nama_kursi_penumpang" id="txt_nama_kursi_penumpang" value=''>

            <input type="hidden" name="txt_gerbong_kerata_global" id="txt_gerbong_kerata_global" value=''>
            <input type="hidden" name="txt_kelas_kerata_global" id="txt_kelas_kerata_global" value=''>

            <input type="hidden" name="txt_kode_booking" id="txt_kode_booking" value=''>
            <input type="hidden" name="txt_total_penumpang_dewasa" id="txt_total_penumpang_dewasa" value='0'>
            <input type="hidden" name="txt_nama_penumpang" id="txt_nama_penumpang" value=''>
            <input type="hidden" name="txt_nama_penumpang_bayi" id="txt_nama_penumpang_bayi" value=''>
            <input type="hidden" name="txt_kelas_name" id="txt_kelas_name" value=''>

            <input type="hidden" name="txt_data_email" id="txt_data_email" value=''>

            <input type="hidden" name="txt_no_kursi" id="txt_no_kursi" value='null'>
            <input type="hidden" name="txt_nama_kursi" id="txt_nama_kursi" value='null'>
            <input type="hidden" id="data_url_get_enkrip" class="data_url_get_enkrip" name="data_url_get_enkrip" value=""/>
            <input type="hidden" name="enkripsi" id="enkripsi" value="">
            <input type="hidden" id="confirmbook_response" name="confirmbook_response" value=""/>
            <input type="hidden" id="payment_response" name="payment_response" value=""/>
        </form>

            <div class="row">
                <div class="col-md-12 col-sm-12 col-xs-12">
                    <div class="x_content" id="group_button_top">
                        <button class="btn btn-lg btn-danger right" type="button" onclick="do_submit()">Bayar Sekarang &nbsp;<i class="fa fa-angle-right"></i></button>
                        <a class="btn btn-lg btn-default right whitelist" id="btn_pindah_kursi">Pindah Kursi &nbsp;</a>
                        <button type="button" class="btn btn-default btn-sm" data-toggle="modal" data-target="#myModal">Batalkan Pesanan</button>
                    </div>
                </div>
            </div>
            <div class="x_panel">
                <div class="x_panel_gray x_panel_alert" id="alert" style="display: none;"></div>
                <div class="row">
                    <div class="col-sm-4">
                        <div class="x_box_content">
                            <p class="title"><b>Berhasil Booking</b></p>
                            <p class="bandara"><i>Booking Success</i></p>
                        </div>
                    </div>
                    <!--                    <div class="col-sm-4">
                                            <div class="x_box_content">
                                                <p class="title">Batas Waktu <i class="bandara">Time Limit</i></p>
                                                <p><b>04 May 2017, 18:45 WIB</b></p>
                                            </div>
                                        </div>                  -->
                    <div class="col-sm-1">
                        <div class="x_box_content">
                            <img src="https://tiket-fastpay.bmsecure.id/assets/images/icon-kai.png" style="width:60px;"/>
                        </div>
                    </div>
                <div class="col-sm-3">
                    <div class="x_box_content">
                        <p class="title">Kode Booking <i class="bandara">Booking Code</i></p>
                        <p><b style="font-size:20px"></b></p>
                    </div>
                </div>
            </div>
            <div class="x_panel_gray">
                <div class="row">
                    <div class="col-sm-12">
                        <p>Detil Pesanan <i  class="bandara">Booking Detils</i></p>
                    </div>
                </div>
            </div>
                        <div class="row">
                <div class="col-xs-12 col-sm-12 col-md-3">
                    <div class="x_box_content">
                        <p class="title">Kereta <span class="bandara"><i>Train</i></span></p>
                        <div class="border_bottom"></div>
                        <p><b>  </b></p>
                        <p class="bandara"> </p>
                    </div>
                </div>
                <div class="col-xs-12 col-sm-6 col-md-3">
                    <div class="x_box_content">
                        <p class="title">Berangkat <span class="bandara"><i>Departure</i></span></p>
                        <div class="border_bottom"></div>
                        <p><b> wib</b></p>
                        <p><b>Kamis, 01 Januari 1970</b></p>
                        <p></p>
                    </div>
                </div>
                                <div class="col-xs-12 col-sm-6 col-md-3">
                    <div class="x_box_content">
                        <p class="title">Kedatangan <span class="bandara"><i>Arrival</i></span></p>
                        <div class="border_bottom"></div>
                        <p><b> wib</b></p>
                        <p><b>Kamis, 01 Januari 1970</b></p>
                        <p></p>
                    </div>
                </div>
                <div class="col-xs-12 col-sm-12 col-md-3">
                    <div class="x_box_content">
                        <p class="title">Detil Harga <span class="bandara"><i>Price Detils</i></span></p>
                        <div class="border_bottom"></div>
                        <table class="table borderless">
                            <tr>
                                <td>Harga Tiket:</td>
                                <td>Rp</td>
                                <td class="text-right">0</td>
                            </tr>
                            <tr>
                                <td>Convenience Fee:</td>
                                <td>Rp</td>
                                <td class="text-right">0</td>
                            </tr>

                            <tr>
                                <td>Disc. Channel:</td>
                                <td>Rp</td>
                                <td class="text-right">0</td>
                            </tr>

                            <tr>
                                <td><b>Total:</b></td>
                                <td>Rp</td>
                                <td class="text-right"><b>0</b></td>
                            </tr>
                                                    </table>

                    </div>
                </div>
            </div>
            <div class="x_panel_gray">
                <div class="row">
                    <div class="col-sm-12">
                        <p>Penumpang <i  class="bandara">Passengers</i></p>
                    </div>
                </div>
            </div>
            <div class="row">
                <div class="col-sm-12">
                    <div class="x_box_content">
                        <table class="table borderless hidden-xs hidden-sm">
                            <thead>
                            <th>Nama Lengkap</th>
                            <th>No Identitas</th>
                            <th>No.Handphone</th>
                            <th>Tempat Duduk</th>
                            </thead>
                                                    </table>

                    </div>
                    <div class="x_box_content">
                                          </div>
                </div>
                <div class="col-xs-12 col-sm-12">
                    <button class="btn btn-lg btn-danger right hidden-xs hidden-sm" type="button" onclick="do_submit()">Bayar Sekarang &nbsp;<i class="fa fa-angle-right"></i></button>
                    <button class="btn btn-lg btn-danger right hidden-md hidden-lg  hidden-xl" style="width:100%;margin-right: 0px;"  type="button" onclick="do_submit()">Bayar Sekarang &nbsp;<i class="fa fa-angle-right"></i></button>

                </div>
            </div>

        </div>

        <div class="row">
            <div class="col-md-12 col-sm-12 col-xs-12">
                <!-- map kursi -->
                <div class="x_panel none" id="map_pindah_kursi">
                    <div class="box-kursi row" id="map_pindah_kursi2">
                        <div class="col-sm-8">
                            <div class="box-seat-map">
                                <div class="clearfix"></div>
                                <div class="col-xs-12 col-sm-12 col-md-3 col-lg-3 col-xl-3" style="padding: 0px;">
                                    <!-- required for floating -->
                                    <!-- Nav tabs -->
                                    <ul class="nav nav-tabs tabs-top hidden-md hidden-lg hidden-xl">
                                                                            </ul>
                                    <ul class="nav nav-tabs tabs-left hidden-xs hidden-sm">
                                                                            </ul>
                                </div>
                                <div class="col-sm-9" style="padding: 0px;">
                                    <div class="tab-content">
                                        <div class="tab-pane active" id="EKS-1">
                                            <p class="lead label_gerbong"></p>
                                            <div id="seat-map">
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div class="col-sm-4">

                            <p class="title">Keterangan Kursi</p>
                            <div class="seat-info">
                                <ul>
                                    <li><span class="terpakai"></span>Kursi Terpakai</li>
                                    <!--<li><span class="kursi-anda"></span>Kursi Default</li>-->
                                    <li><span class="tersedia"></span>Kursi Tersedia</li>
                                    <li><span class="kursi-pilihan"></span>Kursi Pilihan Anda</li>
                                </ul>
                            </div>
                            <input type="hidden" type="text" id="data_kursi" name="data_kursi">
                            <input type="hidden" type="text" id="cek_data" name="cek_data">
                            <input type="hidden" type="text" id="data_wagon_code" name="data_wagon_code" value="">
                            <input type="hidden" type="text" id="data_wagon_no" name="data_wagon_no" value="">
                            <div class="clearfix"> </div>
                            <hr>
                            <div class="info-kai">
                                <p class="text-center" style="font-size:20px;"><i class="fa fa-info-circle"></i></p>
                                <ul>
                                    <li>Peta kursi didapat langsung dari PT. Kereta Api.</li>
                                    <li>Fastravel.co.id tidak bertanggung jawab apabila ada perbedaan susunan kursi dengan penerapan sesungguhnya.</li>
                                    <li>Hubungi call center 121 untuk memastikan peta susunan kursi.</li>
                                </ul>
                            </div>

                            <div class="clearfix"> </div>
                            <hr>
                            <p class="title">Daftar Penumpang</p>
                            <table id="daftar_penumpang" class="table">
                                <thead>
                                <th>Nama</th>
                                <th>Tempat Duduk</th>
                                </thead>
                                <tbody>
                                                                    </tbody>
                            </table>
                            <hr>
                            <div class="center">
                                <a style="margin-left:20px;background-color: #1aff1a;" class="btn btn-lg btn-default center whitelist" onclick="get_new_seat_data()">Konfirmasi Pindah Kursi &nbsp;</a>
                                <!--<button style="margin-left:20px;"class="btn btn-lg btn-danger center" type="button" onclick="do_submit()">Lanjut ke Pembayaran &nbsp;<i class="fa fa-angle-right"></i></button>-->
                            </div>
                            <!--<div class="clearfix"></div>-->
                            <hr>



                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

</div>
<!-- /page content -->
<!-- Modal -->
<div id="myModal" class="modal fade" role="dialog">
  <div class="modal-dialog">
    <!-- Modal content-->
    <div class="modal-content">
      <div class="modal-body">
        <h4>Konfirmasi</h4>
        <p>Apakah anda yakin membatalkan pesanan ini? Mohon informasikan alasan anda</p>
        <textarea id="alasan" name="alasan" class="form-control"></textarea>
        <center id="msgloading" style="font-weight: normal;display:none;">
        Memproses pembatalan pesanan anda<br>
        <img src="https://tiket-fastpay.bmsecure.id/assets/images/ajax-loader.gif">
        </center>
      </div>
      <div class="modal-footer">
        <button type="button" class="btn btn-default" onclick="batalpesan('','')">Batalkan pesanan</button>
        <a class="btn btn-default whitelist" href="https://tiket-fastpay.bmsecure.id/index.php/kereta">Bayar Nanti</a>
        <button type="button" class="btn btn-warning" data-dismiss="modal">Lanjut Bayar</button>
      </div>
    </div>

  </div>
</div>
<style type="text/css">
    .modal-body p,.modal-body strong,.modal-body b{
        font-weight: normal !important;
    }
</style>
<script>
    history.pushState(null, null, location.href);
    window.onpopstate = function () {
        $("#myModal").modal("show");
        history.go(1);
    };
    
    var data_wagon = 'null';
    data_wagon = JSON.parse(data_wagon);
    var price = 50;
    var sc;
    var total_penumpang = "0";
    var penumpang_counter = 0;
    var toggle_pindah_kursi = 1; 
    var selectedwagon='';
    $(document).ready(function () {
        $(".nav li").removeClass("current-page");
        $('#menukereta').addClass('current-page');

        $('#btn_pindah_kursi').click(function (e) {
            if (data_wagon === null) {
                alert('Mohon Maaf, Layanan Pindah Kursi sedang mengalami gangguan sementara');
                return;
            }
            if (toggle_pindah_kursi === 1) {
                toggle_pindah_kursi = 0;
                e.preventDefault();
                $("#map_pindah_kursi").removeClass('none');
                $('html,body').animate({scrollTop: $("#map_pindah_kursi").offset().top}, 'slow');
                do_get_selected_wagon(selectedwagon);
            } else {
                $("#map_pindah_kursi").addClass('none');
                toggle_pindah_kursi = 1;
            }

        });

        /* seat map */
        var $cart = $('#selected-seats'), //Sitting Area
                $counter = $('#counter'), //Votes
                $total = $('#total'); //Total money

        sc = $('#seat-map').seatCharts({
            map: [//Seating chart
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa',
                'aa_a_aa'
            ],
            naming: {
                top: true,
                left: true,
                columns: ['a', 'b','','c', '', 'd', 'e'],
                getLabel: function (character, row, column) {
                    return column;
                }
            },
            classes: ['seat-red', 'seat-big'],
            legend: {//Definition legend
                node: $('#legend'),
                items: [
                    ['a', 'available', 'Tersedia'],
                    ['a', 'unavailable', 'Terisi']
                ]
            },
            click: function () { //Click event
                if (this.status() === 'available') {
                    //optional seat
                    var temp_seat = this.settings.id.replace("_", "").toUpperCase() + ",";
                    var data_kursi = $("#data_kursi").val();
                    data_kursi = data_kursi + temp_seat;
                    $("#data_kursi").val(data_kursi);
                    penumpang_counter = penumpang_counter + 1;
                    if (parseInt(penumpang_counter) > parseInt(total_penumpang)) {
                        penumpang_counter = penumpang_counter - 1;
                        var temp_seat = this.settings.id.replace("_", "").toUpperCase() + ",";
                        var data_kursi = $("#data_kursi").val();
                        data_kursi = data_kursi.replace(temp_seat, "");
                        $("#data_kursi").val(data_kursi);
                        alert("melebihi jumlah penumpang");
                        return this.style();
                    }
                    return 'selected';
                } else if (this.status() === 'selected') { //Checked
                    var temp_seat = this.settings.id.replace("_", "").toUpperCase() + ",";
                    var data_kursi = $("#data_kursi").val();
                    data_kursi = data_kursi.replace(temp_seat, "");
                    $("#data_kursi").val(data_kursi);
                    penumpang_counter = penumpang_counter - 1;
                    return 'available';
                } else if (this.status() === 'unavailable') { //sold
                    return 'unavailable';
                } else {
                    return this.style();
                }
            }
        });
        //sold seat
        var first_wagon_seats = [];

// console.log(data*wagon[0].wagoon_map);
var first_map_seats_selected = data_wagon[0].wagoon_map;
var seat = "";
for (var l in first_map_seats_selected) {
if (first_map_seats_selected[l]["A"] === "av") {
seat = l + "\_a";
first_wagon_seats.push(seat);
}
if (first_map_seats_selected[l]["B"] === "av") {
seat = l + "\_b";
first_wagon_seats.push(seat);
}
if (first_map_seats_selected[l]["C"] === "av") {
seat = l + "\_c";
first_wagon_seats.push(seat);
}
if (first_map_seats_selected[l]["D"] === "av") {
seat = l + "\_d";
first_wagon_seats.push(seat);
}
if (first_map_seats_selected[l]["E"] === "av") {
seat = l + "\_e";
first_wagon_seats.push(seat);
}
if (first_map_seats_selected[l]["F"] === "av") {
seat = l + "\_f";
first_wagon_seats.push(seat);
}
}
//console.log(first_wagon_seats);
do_normalize_seats();
sc.get(first_wagon_seats).status('available');
});
function do_normalize_seats() {
var kode_seat = ["a", "b", "c", "d", "e"];
var normalize_seat = [];
for (var i = 1; i <= 24; i++) {
for (var k in kode_seat) {
var seat = i + "*" + kode_seat[k];
normalize_seat.push(seat);
}
}
sc.get(normalize_seat).status('unavailable');
}
var typeclass="";
function resetlayout(){
for(var a=1;a<=21;a++){
$("#"+a+"_e").show();
        }
        $('.seatCharts-cell').each(function(){
            $(this).show();
        });
        $('.seatCharts-header .seatCharts-cell').each(function(){
            $(this).show();
        });
    }
    function do_get_selected_wagon($values) {
resetlayout();
selectedwagon=$values;
var $value = $values.split("-");
typeclass = $value[0];
var numcolumn=2;

        penumpang_counter = 0;
        $("#data_kursi").val('');
        $('#data_wagon_no').val($value[1]);
        $('#data_wagon_code').val($value[0]);

// console.log($value);
do_normalize_seats();
for (var k in data_wagon) {
if (data_wagon[k].wagoon_code === $value[0] && data_wagon[k].wagoon_number == $value[1]) {
map_seats_selected = data_wagon[k].wagoon_map;
}
}
var seat_toshow = [];
var seat = "";
for (var l in map_seats_selected) {
if (map_seats_selected[l]["A"] === "av") {
seat = l + "\_a";
seat_toshow.push(seat);
}
if (map_seats_selected[l]["B"] === "av") {
seat = l + "\_b";
seat_toshow.push(seat);

            }
            if (map_seats_selected[l]["C"] === "av") {
                seat = l + "_c";
                seat_toshow.push(seat);
            }
            if (map_seats_selected[l]["D"] === "av") {
                seat = l + "_d";
                seat_toshow.push(seat);
            }
            if (map_seats_selected[l]["E"] === "av") {
                seat = l + "_e";
                seat_toshow.push(seat);
            }
            if (map_seats_selected[l]["F"] === "av") {
                seat = l + "_f";
                seat_toshow.push(seat);
            }
            if(map_seats_selected[l]["A"]=="X"){
                $("#"+l+"_"+"a").css("background","white");
            }
            if(map_seats_selected[l]["B"]=="X"){
                $("#"+l+"_"+"b").css("background","white");
            }
            if(map_seats_selected[l]["C"]=="X"){
                $("#"+l+"_"+"c").css("background","white");
            }
            if(map_seats_selected[l]["D"]=="X"){
                $("#"+l+"_"+"d").css("background","white");
            }
            if(map_seats_selected[l]["E"]=="X"){
                $("#"+l+"_"+"e").css("background","white");
            }
            $("#"+l + "_a").parent().show();//tampilkan kursi sesuai rows
            if(map_seats_selected[l]["B"] != "X"){
                if(numcolumn<=2) numcolumn = 2;
            }
            if(map_seats_selected[l]["C"] != "X"){
                if(numcolumn<=3) numcolumn = 3;
            }
            if(map_seats_selected[l]["D"] != "X"){
                if(numcolumn<=4) numcolumn = 4;
            }
            if(map_seats_selected[l]["E"] != "X"){
                if(numcolumn<=5) numcolumn = 5;
            }
        }
        $(".label_gerbong").html($values.replace("_", " "));
        sc.get(seat_toshow).status('available');
        //console.log(numcolumn);
        //console.log('baris:'+l);
        for (var i = parseInt(l)+1; i <= 24; i++) {
            $("#"+i+"_a").parent().hide();
            //console.log("#"+i+"_a");
        }

        if(numcolumn==5){ //A,B,C,D,E
            $('.seatCharts-cell').each(function(){
                if($(this).html()=="e"){
                    $(this).show();
                }
            });
            var spaceno = 1;
            $('.seatCharts-space').each(function(){
                if(spaceno==4) spaceno=1;
                if(spaceno%2==0) $(this).hide();
                spaceno++;
            });
            var spaceheader = 1;
            $('.seatCharts-header .seatCharts-cell').each(function(){
                if(spaceheader==4) $(this).hide();
                spaceheader++;
            });
        }else if(numcolumn==4){ //JIKA ABCD
            $('.seatCharts-cell').each(function(){
                if($(this).html()=="e"){
                    $(this).hide();
                }
            });
            var spaceno = 1;
            $('.seatCharts-space').each(function(){
                if(spaceno%3==0) $(this).hide();
                spaceno++;
            });
            var spaceheader = 1;
            $('.seatCharts-header .seatCharts-cell').each(function(){
                if(spaceheader==1) $(this).hide();
                if(spaceheader%6==0) $(this).hide();
                if(spaceheader%7==0) $(this).show();
                spaceheader++;
            });
        }else if(numcolumn==3){ //JIKA ABCD
             $('.seatCharts-space').each(function(){
                if($(this).html()==""){
                    $(this).remove();
                }
            });
            for(var a=1;a<=30;a++){
                $("#"+a+"_a").after('<div class="seatCharts-cell seatCharts-space"></div>');
            }
            $('.seatCharts-header .seatCharts-cell').each(function(){
                if($(this).html()==""){
                    $(this).remove();
                }
            });
            $('.seatCharts-header .seatCharts-cell').each(function(){
                if($(this).html()=="d" || $(this).html()=="e")
                    $(this).remove()
            });
            $('.seatCharts-header .seatCharts-cell').each(function(){
                if($(this).html()=="a"){
                    $(this).before('<div class="seatCharts-cell"></div>');
                    $(this).after('<div class="seatCharts-cell"></div>');
                }
                if($(this).html()=="c"){
                    $(this).after('<div class="seatCharts-cell"></div><div class="seatCharts-cell"></div>');
                }
            });
            /*$('.seatCharts-cell').each(function(){
                if($(this).html()=="d" || $(this).html()=="e"){
                    $(this).hide();
                }
            });
            var spaceno = 1;
            $('.seatCharts-space').each(function(){
                if(spaceno%2==0) $(this).hide();
                spaceno++;
            });
            var spaceheader = 1;
            $('.seatCharts-header .seatCharts-cell').each(function(){
                if(spaceheader==0) $(this).hide();
                if(spaceheader%6==0) $(this).hide();
                spaceheader++;
            });*/
        }
    }

    var hrefclick = 'https://tiket-fastpay.bmsecure.id/index.php/kereta';
    $('a').bind("click", function() {
        hrefclick = $(this).attr("href");
        if($(this).html()=="Bayar Nanti"){
            window.location.href =hrefclick;
            return true;
        }else{
            if(!$(this).hasClass("whitelist"))
                $("#myModal").modal("show");
            return false;
        }
    });
    function batalpesan(id_trx,book_code){
        var alasan = $("#alasan").val();
        if(alasan.length<8){
            alert("Harap mengisi alasan dengan benar");
            return false;
        }else{
            $("#msgloading").show();
            setTimeout(function(){
                if(hrefclick=="" || hrefclick=="undefined" || hrefclick.indexOf("undefined") !== -1){
                    hrefclick = 'https://tiket-fastpay.bmsecure.id/index.php/kereta';
                }
                window.location = hrefclick;
            }, 6000);

            var data = {
                id_trx: id_trx,
                book_code: book_code,
                alasan: alasan
            };
            $.ajax({
                url: 'https://tiket-fastpay.bmsecure.id/index.php/kereta/cancel_book',
                type: "POST",
                data: data,
                success: function (msg) {
                    //if(hrefclick=="" || hrefclick=="undefined" || hrefclick.indexOf("undefined") !== -1){
                        hrefclick = 'https://tiket-fastpay.bmsecure.id/index.php/kereta';
                    //}
                    window.location = hrefclick;
                }
            });
        }
    }
    function do_submit() {
        var data_total_sales = "0";
        if (confirm("Anda akan melakukan pembayaran dengan total pembayaran senilai Rp " + data_total_sales + " \nApakah anda yakin melakukan pembayaran ini ?")) {
            $.blockUI({
                message: '<img id="img-spinner" src="https://tiket-fastpay.bmsecure.id/static/fastravel/images/ajax_loader.gif" alt="Loading"/>',
                overlayCSS: {
                    opacity: .0
                }
            });
            var environment = 'production';
            if (environment === 'development' || environment === 'sa_fastravel' || environment === 'production') {
                do_submit_action();
            } else {
                $.ajax({
                    url: 'http://127.0.0.1:/?act=CEK',
                    type: "GET",
                    success: function (msg) {
                        $('#enkripsi').val(msg);
                        fill_data_enkripsi(data_url_get_enkrip.length,"payment");
                    },
                    error: function (msg) {
                        $.unblockUI();
                        alert('ANDA BELUM MELAKUKAN LOGIN');
                    }
                });
            }
        }
    }

    function fill_data_enkripsi(k,type)
    {
       if (k > 0)
        {
            $.ajax({
                url: data_url_get_enkrip[k - 1].url_get_enkrip,
                type: "GET",
                success: function (msg)
                {
                    data_url_get_enkrip[k - 1].enkripsi = msg;
                    fill_data_enkripsi(k - 1,type);
                },
                error: function (msg)
                {
                    data_url_get_enkrip[k - 1].enkripsi = "";
                    fill_data_enkripsi(k - 1,type);
                }
            });
        }
        else
        {
            $(".data_url_get_enkrip").val(JSON.stringify(data_url_get_enkrip));
            if(type === "change_seat"){
                var data_kursi = $("input[name=data_kursi]").val();
                var data_wagon_no = $("#data_wagon_no").val();
                var data_wagon_code = $("#data_wagon_code").val();//wagon_code.split('|');

                var data = {
                    data_reff_id: $("#txt_reff_id").val(),
                    data_book_code: $("#txt_kode_booking").val(),
                    data_wagon_code: data_wagon_code,
                    data_wagon_no: data_wagon_no,
                    data_seat_number: data_kursi,
                    data_url_get_enkrip: $(".data_url_get_enkrip").val(),
                    enkripsi: $("#enkripsi").val()
                };

                $.ajax({
                    url: "https://tiket-fastpay.bmsecure.id/kereta/kereta_new_seat",
                    type: "POST",
                    data: data,
                    async: false,
                    success: function (msg)
                    {
                        $.unblockUI();
                        var data = msg.split('|');

                        if (data[0].trim() === '00')
                        {
                            get_new_seat(data[2], data[3], data[4], data[5], data[6]);
                            $("#map_pindah_kursi").addClass('none');
                            toggle_pindah_kursi = 1;
                            alert(data[1] + ', Silahkan lanjutkan ke proses pembayaran');
                        }
                        else if (data[0] === '510403')
                        {
                            alert('Mohon maaf, ' + 'Jumlah kursi yang dipilih tidak sesuai dengan jumlah penumpang');
                        }
                        else
                        {
                            alert(data[1]);
                        }
                    },
                    error: function (msg)
                    {
                        $.unblockUI();
                        alert('Gagal mendapatkan data dari server');
                        console.log(msg);
                    }
                });

            }else if(type == "payment"){
                do_submit_action();
            }
        }
    }

    function do_submit_action()
    {
        var data_to_post = {
            'data_url_get_enkrip': $('.data_url_get_enkrip').val(),
            'txt_departure_date': $('#txt_departure_date').val(),
            'txt_departure_time': $('#txt_departure_time').val(),
            'txt_arrival_time': $('#txt_arrival_time').val(),
            'txt_origination_name': $('#txt_origination_name').val(),
            'txt_destination_name': $('#txt_destination_name').val(),
            'txt_origination': $('#txt_origination').val(),
            'txt_destination_booking': $('#txt_destination_booking').val(),
            'txt_train_name': $('#txt_train_name').val(),
            'txt_train_class': $('#txt_train_class').val(),
            'txt_kode_booking': $('#txt_kode_booking').val(),
            'txt_nama_penumpang': $('#txt_nama_penumpang').val(),
            'txt_hp_penumpang': $('#txt_hp_penumpang').val(),
            'txt_id_penumpang': $('#txt_id_penumpang').val(),
            'txt_tgl_lahir_penumpang': $('#txt_tgl_lahir_penumpang').val(),
            'txt_total_penumpang_dewasa': $('#txt_total_penumpang_dewasa').val(),
            'txt_kelas_penumpang': $('#txt_kelas_penumpang').val(),
            'txt_gerbong_penumpang': $('#txt_gerbong_penumpang').val(),
            'txt_nama_penumpang': $('#txt_nama_penumpang').val(),
            'txt_nama_penumpang_bayi': $('#txt_nama_penumpang_bayi').val(),
            'txt_nama_kursi_penumpang': $('#txt_nama_kursi_penumpang').val(),
            'txt_normal_sales': $('#txt_normal_sales').val(),
            'txt_extra_fee': $('#txt_extra_fee').val(),
            'txt_discount': $('#txt_discount').val(),
            'txt_total_sales': $('#txt_total_sales').val(),
            'txt_reff_id': $('#txt_reff_id').val(),
            'txt_nama_pemesan': $('#txt_nama_pemesan').val(),
            'txt_hp_pemesan': $('#txt_hp_pemesan').val(),
            'txt_email_pemesan': $('#txt_email_pemesan').val()
        };

        $.ajax({
            url: "https://tiket-fastpay.bmsecure.id/kereta/payment_async",
            type: "POST",
            data: data_to_post,
            cache: false,
            success: function (response)
            {
                var msg = JSON.parse(response);

                if (msg.confirmbook_response.rc === "00")
                {
                    if (msg.payment_response.rc === "00")
                    {
                        $("#confirmbook_response").val(JSON.stringify(msg.confirmbook_response));
                        $("#payment_response").val(JSON.stringify(msg.payment_response));
                        $("#frm_review_boking").submit();
                    }
                    else
                    {
                        $.unblockUI();
                        var ms = msg.payment_response.rd;
                        if (ms === "SALDO ANDA TIDAK MENCUKUPI")
                            ms = 'Saldo anda tidak mencukupi untuk melakukan pembayaran';
                        $("#alert").html(ms).fadeOut().fadeIn();
                    }
                }
                else
                {
                    $.unblockUI();
                    var ms = msg.payment_response.rd;
                    if (ms === "SALDO ANDA TIDAK MENCUKUPI")
                    {
                        ms = 'Saldo anda tidak mencukupi untuk melakukan pembayaran';
                    }
                    $("#alert").html(ms).fadeOut().fadeIn();
                }
            },
            error: function () {
                $.unblockUI();
            }
        });
    }

    function get_new_seat_data()
    {
        var data_kursi = $("input[name=data_kursi]").val();
        var data_wagon_no = $("#data_wagon_no").val();
        var data_wagon_code = $("#data_wagon_code").val();//wagon_code.split('|');
        var data = {
            data_reff_id: $("#txt_reff_id").val(),
            data_book_code: $("#txt_kode_booking").val(),
            data_wagon_code: data_wagon_code,
            data_wagon_no: data_wagon_no,
            data_seat_number: data_kursi,
            data_url_get_enkrip: $(".data_url_get_enkrip").val(),
            enkripsi: $("#enkripsi").val()
        };

        if (data_kursi === '')
        {
            alert("Silahkan pilih kursi terlebih dahulu");
        }
        else
        {

         //loading(1);

     var environment = 'production';

         if (environment === 'development' || environment === 'sa_fastravel' || environment === 'production')
         {
            $.ajax({
                url: "https://tiket-fastpay.bmsecure.id/kereta/kereta_new_seat",
                type: "POST",
                data: data,
                cache: false,
                success: function (msg)
                {
                    $.unblockUI();

                    var data = msg.split('|');

                    if (data[0].trim() === '00')
                    {
                        get_new_seat(data[2], data[3], data[4], data[5], data[6]);

                        $("#map_pindah_kursi").addClass('none');

                        toggle_pindah_kursi = 1;

                        alert(data[1] + ', Silahkan lanjutkan ke proses pembayaran');
                    }
                    else if (data[0] === '510403')
                    {
                        alert('Mohon maaf, ' + 'Jumlah kursi yang dipilih tidak sesuai dengan jumlah penumpang');
                    }
                    else
                    {
                        alert(data[1]);
                    }
                },
                error: function (msg)
                {
                    alert('Gagal mendapatkan data dari server');
                    console.log(msg);
                }
            });
      }
          else
          {
                //set confirm
                var validation = confirm("Anda akan melakukan pindah kursi?");

                if(validation)
                {
                    $.ajax({
                        url: 'http://127.0.0.1:/?act=CEK',
                        type: "GET",
                        async: false,
                        success: function (msg) {

                                 $('#enkripsi').val(msg);
                                 fill_data_enkripsi(data_url_get_enkrip.length,"change_seat");
                        },
                        error: function () {
                            alert('ANDA BELUM MELAKUKAN LOGIN');
                            $.unblockUI();
                        }

                    });

                }
            }
        }
    }
    function get_new_seat(book_code, wagon, wagon_no, seat_no, id_trx)
    {
        var wagon_no_temp = wagon_no.split(',');

        var seat_no_temp = seat_no.split(',');

        for (var i = 0; i < parseInt(total_penumpang); i++)
        {
            $(".kursi_penumpang_" + (i + 1)).html(wagon + "-" + wagon_no_temp[i] + "/" + seat_no_temp[i]);
        }

        $("#txt_kode_booking").val(book_code);

        $("#txt_reff_id").val(id_trx);
    }

</script>
<!--tkn:-->
<div class="modal fade" id="FTModal" role="dialog">
    <div class="modal-dialog">
        <div class="modal-content">
            <div class="modal-header">
                <button type="button" class="close" data-dismiss="modal" style="font-size: 3em;">&times;</button>
                <h4 class="modal-title"><img src="https://www.fastpay.co.id/assets/images/logo-fastpay/fastpay.png" width="170px" style="margin-left:12px;"></h4>
            </div>
            <div class="modal-body">
                <div id="pilihMenu" class="row">
                    <div class="col-xs-12">
                        Menu Armada
                    </div>
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/pesawat"> <button type="button" class="btn btn-default btn-lg text-center" ><i class="fa fa-plane fa-2x"></i><br>Pesawat</button></a>
                    </div>
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/kereta"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-train fa-2x"></i><br>Kereta</button></a>               
                    </div>
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/hotel"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-bed fa-2x"></i><br>Hotel</button> </a>
                    </div>
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/kapal"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-ship fa-2x"></i><br>Pelni</button> </a>
                    </div>
                    <div class="col-xs-12">
                        Administrasi
                    </div>
                    
                    
                    <div class="col-xs-4" style="display:none;">
                        <a href="https://report.fastravel.co.id" target="_blank"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-desktop fa-2x"></i><br>Reports</button> </a>
                    </div>
                    
                    <div class="col-xs-4">
                        
                        <div class="dropdown">
                            <button type="button" data-toggle="dropdown" class="btn btn-default btn-lg text-center"><i class="fa fa-list-ul fa-2x" style="width: 36px;"></i><br>Laporan
                            </button>
                            <ul class="dropdown-menu">
                                <li id="transaksi"><a href="https://tiket-fastpay.bmsecure.id/laporan/transaksi">Transaksi All</a></li>
                                <li id="komisitiketpesawat"><a href="https://tiket-fastpay.bmsecure.id/pesawat/komisi_pesawat">Komisi Tiket Pesawat</a></li>
                                <li id="mutasisaldo"><a href="https://tiket-fastpay.bmsecure.id/laporan/mutasi_saldo">Mutasi Saldo</a></li>
                                <li id="bonusdankomisi"><a href="https://tiket-fastpay.bmsecure.id/laporan/bonus_dan_komisi" style="display: none;">Bonus & Komisi</a></li>
                                <li id="resumetransaksi"><a href="https://tiket-fastpay.bmsecure.id/laporan/resume_transaksi">Resume Transaksi</a></li>
                            </ul>
                        </div>
                    
                    </div>
                    <div class="col-xs-4">
                        
                        <div class="dropdown">
                            <button type="button" data-toggle="dropdown" class="btn btn-default btn-lg text-center"><i class="fa fa-cog fa-2x" style="width: 36px;"></i><br>Laporan
                            </button>
                            <ul class="dropdown-menu">
                                <li id="menucek-kode-booking"><a href="https://tiket-fastpay.bmsecure.id/pesawat/check_code_booking">Cek Kode Booking Pesawat</a></li>
                                <li id="menucek-kode-booking"><a href="https://tiket-fastpay.bmsecure.id/kereta/check_code_booking">Cek Kode Booking Kereta</a></li>  
                                <li id="menucetak-ulang"><a href="https://tiket-fastpay.bmsecure.id/admin/cetak_ulang">Cetak Ulang</a></li>
                                <li id="menusetting-fee-pesawat"><a href="https://tiket-fastpay.bmsecure.id/pesawat/prefee">Setting Fee Pesawat</a></li>
                                <li id="menurefund-pesawat"><a href="https://tiket-fastpay.bmsecure.id/pesawat/refund_pesawat">Refund Pesawat</a></li>
                            </ul>
                        </div>
                    
                    </div>
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/pax"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-users fa-2x"></i><br/>Penumpang</button> </a>
                    </div>
                    
                    <div class="col-xs-4">
                         <div class="dropdown">
                            <button type="button" data-toggle="dropdown" class="btn btn-default btn-lg text-center"><i class="fa fa-ticket fa-2x" style="width: 36px;"></i><br>Pembayaran
                            </button>
                            <ul class="dropdown-menu">
                                <li id="menupembayaranpelni"><a href="https://tiket-fastpay.bmsecure.id/kapal/check_code_booking">Tiket Pelni</a></li>
                            <li id="menupembayarankereta"><a href="https://tiket-fastpay.bmsecure.id/kereta/cek_online_kereta">Tiket Kereta</a></li>
                            </ul>
                        </div>
                    </div>
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/admin/deposit"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-money fa-2x"></i><br>Deposit</button> </a>
                    </div>
                    <div class="col-xs-4">
                        <a  href="https://support.fastpay.co.id:4434/phplive/phplive.php?d=0&amp;onpage=livechatimagelink&amp;title=Live+Chat+Image+Link" target="_blank" data-toggle="tooltip"> <button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-phone fa-2x"></i><br>Bantuan</button> </a>
                    </div>
                    
                    <div class="col-xs-4">
                        <a href="https://tiket-fastpay.bmsecure.id/admin/signout"><button type="button" class="btn btn-default btn-lg text-center"><i class="fa fa-sign-out fa-2x"></i><br>Log out</button> </a>
                    </div>
                    
                    
                    
                    
                </div>

            </div>
            <div class="modal-footer">
                <i>Tampilan Administrasi terbaik ketika di buka di komputer.</i>
            </div>
        </div>
    </div>

</div>
<footer>
  <div class="pull-right">
  Sentra Bisnis Fastpay powered by PT.BIMASAKTI MULTI SINERGI
  </div>
  <div class="clearfix"></div>
</footer>
<!-- /footer content -->
  </div>
</div>
<!-- jQuery -->
<!-- Bootstrap -->
<script src="https://tiket-fastpay.bmsecure.id/assets/vendors/bootstrap/dist/js/bootstrap.min.js"></script>
<!-- FastClick -->
<script src="https://tiket-fastpay.bmsecure.id/assets/vendors/fastclick/lib/fastclick.js"></script>
<!-- Selection -->
<script src="https://tiket-fastpay.bmsecure.id/assets/js/jquery-selection.js"></script>

<!-- bootstrap-daterangepicker -->
<script src="https://tiket-fastpay.bmsecure.id/assets/js/moment/moment.min.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/moment/locale.min.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/jquery.datePicker.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/jquery.timepicker.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/lazysizes.js"></script>

<!-- Custom Theme Scripts -->
<script src="https://tiket-fastpay.bmsecure.id/assets/build/js/custom.min.js?v=1"></script>
<!-- select2 -->
<script src="https://tiket-fastpay.bmsecure.id/assets/vendors/select2/dist/js/select2.full.min.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/assets/js/autocomplete-pesawat.js"></script>
<script src="https://tiket-fastpay.bmsecure.id/static/js/jquery.blockUI.js"></script>
<!-- LazyLoad -->
<script type="text/javascript" src="https://tiket-fastpay.bmsecure.id/assets/js/lazysizes.js"></script>

<script type="text/javascript">
    function alertMessage(message) {
        $('#alert_modal').html(message);
        var span = document.getElementsByClassName("close")[0];
        $('#FTModal').show();
        span.onclick = function () {
            $('#FTModal').hide();
        };
        window.onclick = function (event) {
            if (event.target === $('#FTModal')[0]) {
                $('#FTModal').hide();
            }
        };
    }
    function download_etiket(produk,id_transaksi){
      window.location.href = "https://tiket-fastpay.bmsecure.id/index.php/admin/generate_cetak_ulang/"+produk+"/"+id_transaksi;
    }
    function download_etiket(produk,id_transaksi){
      window.location.href = "https://tiket-fastpay.bmsecure.id/index.php/admin/generate_cetak_ulang/"+produk+"/"+id_transaksi;
    }

    function set_loading(condition){
        if(condition == true){
            $('.is-loading').css('display', 'flex');
        }else{
            $('.is-loading').css('display', 'none');
        }
    }
    
</script>
<!-- Piwik
$(".pax_name").autocomplete({
        source: function( request, response ) {
          $.getJSON( "https://tiket-fastpay.bmsecure.id/admin/data_pax", {
            nama: request.term,
            produk:id_produk_pax
          },response );
        },
        select: function (event, ui) {
            $(this).closest(".pax").find(".pax_name").val(ui.item.pax_name);
            $(this).closest(".pax").find(".pax_firstname").val(ui.item.pax_firstname);
            $(this).closest(".pax").find(".pax_lastname").val(ui.item.pax_lastname);
            $(this).closest(".pax").find(".pax_email").val(ui.item.pax_email);
            $(this).closest(".pax").find(".pax_hp").val(ui.item.pax_hp);
            $(this).closest(".pax").find(".pax_typeid").val(ui.item.pax_typeid);
            $(this).closest(".pax").find(".pax_id").val(ui.item.pax_id);
            pax_birthdate = ui.item.pax_birthdate;
            if(id_produk_pax=="PESAWAT" && pax_birthdate!=""){
              //pax_birthdate = pax_birthdate.split("-");
              //$(this).closest(".pax").find(".pax_birthdate").val(pax_birthdate[2]+'/'+pax_birthdate[1]+'/'+pax_birthdate[0]);
            }
            if((id_produk_pax=="RAILINK" || id_produk_pax=="KERETA") && pax_birthdate!=""){
              /*$(this).closest(".pax").find(".pax_birthdate").val(pax_birthdate);
              pax_birthdate = pax_birthdate.split("-");
              $(this).closest(".pax").find(".pax_d").val(pax_birthdate[2]);
              $(this).closest(".pax").find(".pax_m").val(pax_birthdate[1]);
              $(this).closest(".pax").find(".pax_y").val(pax_birthdate[0]);*/
            }
            return false;
        }
    });
-->

</body>
</html>
