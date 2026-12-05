# CoD2 Dedicated Server (Dokploy)

Call of Duty 2 **1.3** Linux dedicated server + **[zk_libcod](https://github.com/ibuddieat/zk_libcod)** (güvenlik yamaları, rate-limit, 1.0/1.2 proxy). GitHub Actions imajı derler, GHCR'a basar ve Dokploy'u tetikler. İmajda **oyun verisi yoktur**. Oyun verisi sunucudaki `cod2-gamedata` volume'unda durur.

## Neden bu yığın?

| Seçenek | Durum (Kasım 2026) | Karar |
|---|---|---|
| **zk_libcod** (ibuddieat) | Aktif (son commit 2026-11-15). 1.3 binary'sine LD_PRELOAD ile yüklenir. Exploit yamaları, paket ve RCON rate-limit, `g_banIPs`, sabit zamanlı şifre karşılaştırma, auth timeout (5 sn), 1.0/1.2 proxy | ✅ Kullanılıyor |
| CoD2x (callofduty2x) | Aktif (v1.4.6.8). Sunucuda yalnızca **CoD2x istemcilerini kabul ediyor**. Vanilla 1.3 istemci reddediliyor (`SV_DirectConnect`, protocol_cod2x kontrolü) | ❌ Her oyuncunun CoD2x kurması gerekirdi |
| voron00/libcod | 2022'den beri güncellenmiyor | ❌ |
| "OpenCoD2-Plus" | Böyle bir proje bulunamadı | — |

**Sürüm uyumluluğu:** 1.3 (protocol 118) fiili standarttır; Steam sürümü 1.3'tür. Ana port 1.3 istemcileri alır. zk_libcod proxy'leri sayesinde 1.2 (protocol 117) ve 1.0 (115) istemciler de ayrı portlardan aynı oyuna girer. Bu istemcilerin GUID'i 0 olur.

## Dosyalar

```
Dockerfile                  build: Ubuntu 24.04 + gcc-multilib → libcod2.so ; runtime: Ubuntu 24.04 i386 libs, non-root
docker/entrypoint.sh        config bootstrap, secrets.cfg, proxy, log rotation, donma bekçisi (watchdog)
docker/healthcheck.sh       UDP getinfo
config/server.cfg           panel yokken kullanılan varsayılan ayarlar
panel/                      web paneli (Go, tek binary, arayüz gömülü)
docker-compose.yml          Dokploy (Compose) dosyası: cod2 + panel
docker-compose.local.yml    Docker Desktop testi
.github/workflows/build-deploy.yml
```

## Web paneli

**https://cod2.emirhankiziloglu.com**: Traefik üzerinden HTTPS, Let's Encrypt sertifikası.

| Sayfa | Ne yapılır |
|---|---|
| Genel bakış | Durum, oyuncular (skor, ping, IP), at / yasakla, harita değiştir, haritayı yeniden başlat, sonraki harita, oyunculara mesaj |
| Maç ayarları | Oyun modu (CTF, TDM, S&D, HQ, DM); her mod için süre / skor / raund sınırı; dost ateşi, ölüm kamerası, takım dengesi, oylama; vuruş hissi (vuruş işaretleri, öldürme yazıları, TAB istatistikleri, maç sonu ödülleri); eğlence modu (Gun Game, sadece kafa, sadece tabanca, sadece keskin nişancı, düşük yerçekimi, hızlı koşu) |
| Harita rotasyonu | 15 orijinal haritadan seçim ve sıralama, "şimdi oyna", her harita için iki tarafın ulusu (Müttefik: Amerikan / İngiliz / Rus; Mihver: Alman / Amerikan / İngiliz / Rus) |
| Silahlar | 23 stok silah ve bombayı tek tek ya da sınıf sınıf (ör. tüm keskin nişancı tüfekleri) açma / kapatma |
| Olay günlüğü | Öldürmeler, sohbet, giriş-çıkış, bayrak olayları (canlı) |
| Yasaklar | IP yasaklarını ekleme ve kaldırma (kalıcı) |
| Konsol | Doğrudan RCON komutu |
| Sunucu ayarları | Sunucu adı, giriş şifresi, oyuncu sınırı, karşılama mesajı, panel şifresi, sunucuyu yeniden başlatma |

**Nasıl çalışır:**
- Ayarlar `/config/panel/settings.json` dosyasında durur.
- Panel bundan `/config/main/server.cfg` dosyasını üretir, ardından RCON ile `exec server.cfg` çalıştırır.
- Süre, skor, şifre ve sunucu adı değişiklikleri anında geçerli olur. Oyun modu ve oyuncu sınırı sonraki haritada (ya da "haritayı hemen yeniden yükle" seçilirse hemen) değişir.
- **Harita başına takımlar:** Her harita için iki tarafın ulusu ayrı seçilir.
  - *Müttefik:* Stok harita betiği ulusu sabit yazar (Toujane ve Matmata: İngiliz). Panel o haritanın betiğini sunucunun kendi iwd dosyalarından okur, `game["allies"]` satırını değiştirir ve `/config/main/maps/mp/<harita>.gsc` olarak yazar.
  - *Mihver:* Stok betikler yalnızca Alman Mihver'i destekler. Takım seçim menüsünün adı iki ulustan oluşur ve oyuncuların bilgisayarında sadece "…german" menüleri vardır. Bu yüzden oyun mantığı için Mihver Alman kalır; panel harita betiğine `game["panel_axis"]` ekler. `_panel_fx.gsc` ile birkaç stok betiğe (`_weapons`, `_menus`, `_quickmessages` ve oyun modları) eklenen tek satırlık kancalar şunları seçilen ulusa çevirir: askerler, silah menüsü, tabanca, bombalar, telsiz sesleri, kafa ve skor ikonları, CTF bayrakları, HQ telsiz ikonu ve skor tablosu. Takım seçim ekranında Mihver hâlâ "Alman" yazar; bu ekran oyuncunun bilgisayarındaki menüden gelir.
  - İki taraf aynı ulus olamaz; panel bunu kaydetmez.
  - Değişiklik o harita bir sonraki yüklendiğinde geçerli olur; oyunculara bir şey kurdurmaz. Hangi kopyanın çalıştığını `rcon panel_allies` / `rcon panel_axis` gösterir. Depoda hiçbir oyun betiği tutulmaz.
- **Vuruş hissi** ([panel/fx/_panel_fx.gsc](panel/fx/_panel_fx.gsc), bu depodaki kendi kodumuz). Yalnızca her istemcinin zaten yüklediği stok ses ve görselleri kullanır, indirme gerekmez. İki parçası var:
  - Gelişmiş vuruş işaretleri (`panel_fx_hits`):
    - normal vuruş: stok beyaz işaret;
    - kafadan vuruş: kırmızı, biraz daha büyük işaret ve oyunun kendi kafa vuruşu sesi (`bullet_impact_headshot`);
    - öldüren vuruş: büyük kırmızı işaret.
  - Öldürme yazıları (`panel_fx_announce`):
    - öldürene, nişangâhın hemen altında iki satırlık küçük ve renkli yazı: HEADSHOT, DOUBLE / TRIPLE / MULTI KILL (4 saniye içinde), 5-10-15… KILL STREAK, FIRST BLOOD;
    - herkese, sol alttaki akışta: ilk kan, seriler ve 5+ serinin bitişi.
    - CTF'te: bayrak alındı / kaçırıldı / kurtarıldı yazıları, bayrak taşıyanı öldürene FLAG CARRIER DOWN.
    - Asist: son 10 saniyede kurbana hasar veren takım arkadaşına ASSIST yazısı ve sayısı.
  - TAB istatistikleri (`panel_fx_stats`): skor tablosunun üst satırında (oyun modunun hedef cümlesinin yerinde) herkesin kendi öldürme, ölüm, asist, kafa vuruşu (yüzdesiyle), en uzun seri ve CTF'te bayrak sayıları.
  - Maç sonu ödülleri (`panel_fx_awards`): maç sonu skor tablosunun aynı satırında kazanan ve skor, MVP, en çok öldüren, kafa vuruşu, en uzun seri, bayrak (CTF) ya da asist, en çok ölen. Ayrıca oyun kaydına `PFX;awards;…` satırı düşer.
  - Sayımlar S&D raundları boyunca birikir, her yeni haritada sıfırlanır.
  - Neden o satır: CoD2 maç sonu ekranında (intermission) betik HUD öğelerini hiç çizmez, yalnızca skor tablosunu ve `cg_objectiveText` istemci cvar'ını gösterir.
- **Eğlence modu** (`panel_fun`, harita yüklenirken okunur):
  - Gun Game: 14 silahlık sıra, son silahla (Luger) öldüren kazanır ve herkes baştan başlar; bıçakla (dipçikle) öldürülen bir seviye düşer.
  - Sadece kafa: yalnızca kafa / kask isabetleri hasar verir.
  - Sadece tabanca, sadece keskin nişancı: herkes kendi ulusunun tabancası / dürbünlü tüfeğiyle doğar, yerden alınan silahlar geri alınır.
  - Düşük yerçekimi (`g_gravity 350`) ve hızlı koşu (`g_speed 250`) anında değişir.
  - Panelde Genel bakış → Hızlı işlemler'de mod seçimi var; "Uygula" haritayı hemen yeniden yükler.
- **Depar (Shift ile koşma)** (`panel_sprint`, anında): CoD2'de depar yok. Açıkken "nefes tut" tuşu (`+holdbreath`) basılıyken ileri, ayakta ve nişan almadan koşan oyuncunun hızı zk_libcod'un oyuncuya özel `setSpeed` işleviyle artar. Gerçeğe ve yeni CoD oyunlarına yakın ayar varsayılandır:
  - hız artışı %50 (`panel_sprint_pct`, panelden %10–100): CoD2'nin normal koşusu ≈ 4,8 m/sn, teçhizatlı bir askerin deparı ≈ 7 m/sn;
  - hız 0,25 saniyede artarak oturur, birden fırlamaz;
  - ateş edince depar kesilir, devam etmek için Shift'e yeniden basmak gerekir; şarjör doldururken depar sürer (boş şarjörle ateşe basıp doldurmayı başlatmak da depar kesmez);
  - süre 5 saniye (`panel_sprint_time`, panelden 2–10), dolması yaklaşık iki katı sürer ve yalnızca tuş bırakılınca başlar;
  - CTF'te bayrak taşıyan depar atamaz; kalan dayanıklılık ekranın alt ortasındaki çubukta görünür.

  Oyuncuların bir kez `/bind SHIFT +holdbreath; bind MOUSE3 +melee` yapması gerekir (davet sayfasında var); sunucu oyuncunun tuşlarını değiştiremez.
- **Ses** (Maç ayarları → Ses):
  - Ortam sesini kapat (`panel_quiet_ambient`, harita yüklenirken): haritanın rüzgâr / uzak savaş döngüsü `ambientStop` ile durur, ayak sesleri belirginleşir. Ayak sesi eşiği (`player_footstepsThreshhold`) zaten en duyulur değerde (0).
  - Ses kalitesi 44 kHz (`panel_snd44`): oyunculara doğduklarında `snd_khz 44` gönderilir (CoD2 varsayılanı 22 kHz). Oyuncunun ayarına kaydedilir, oyunu bir sonraki açışında geçerli olur. Davet sayfasında hemen geçerli olan `/snd_khz 44; snd_restart` komutu da var.
  - 7.1 / surround: CoD2 en fazla stereo ve basit 3D ses verir; oyuncu tarafında Windows Sonic ya da benzeri kulaklık sanallaştırması kullanılabilir. Sunucu bunu değiştiremez.

  Panel, beş stok oyun modu betiğine (`ctf`, `tdm`, `sd`, `hq`, `dm`) dört tek satırlık kanca ekleyip `/config/main/maps/mp/gametypes/` altına yazar. Üç ayar da kapatılırsa bu dosyaları siler, sunucu tamamen stok betiklere döner.
  Yazılar oyunda tanımlı olmayan metinlerdir; istemci bunları olduğu gibi gösterir. Bir oyuncunun konsolunda `loc_warnings 1` açıksa yazılar `UNLOCALIZED(...)` ile sarılı görünür. Ayarlar cvar olduğu için açıp kapatmak devam eden maça hemen yansır; dosyaların kurulması ya da kaldırılması bir sonraki harita yüklemesinde geçerli olur.

**Panel şifresi:** İlk açılışta rastgele üretilir. Okumak için:
```bash
ssh dokploy-server docker run --rm -v cod2-config:/c:ro alpine cat /c/panel/admin_password
```
Şifre paneldeki *Sunucu ayarları → Panel şifresi* bölümünden değiştirilir; değiştirilince bu dosya silinir. İstersen Dokploy env'e `PANEL_PASSWORD` de verebilirsin; bu yalnızca ilk kurulumda kullanılır.

**Güvenlik:**
- Şifre PBKDF2-SHA256 (210k tur) ile saklanır.
- Oturum çerezi imzalı, `HttpOnly`, `Secure` ve `SameSite=Strict`.
- Her değişiklik isteğinde CSRF başlığı (`X-Panel`) aranır.
- 5 hatalı girişten sonra o IP 15 dakika kilitlenir.
- Sıkı CSP uygulanır.
- Tüm işlemler `/config/panel/audit.log` dosyasına yazılır.

## Kararlılık ve ping ayarları

- **`sv_fps 20`:** CoD2'nin oyun mantığı 20 Hz'e göre yazılmış. Değiştirmek animasyonları ve fiziği bozar.
- **`g_forceRate 25000`, `g_forceSnaps 20` (zk_libcod):** Düşük `rate` ayarıyla gelen bir oyuncu bile tam bant genişliği ve saniyede 20 güncelleme alır. Takılma ve ışınlanma gibi hissetmenin en yaygın sebebi buydu.
- **`cpu_shares: 4096`:** Sunucudaki diğer siteler CPU'yu sıkıştırdığında oyun sunucusu önceliklidir. Limit 2 CPU, 768 MB.
- **Donma bekçisi:** Sunucu 1 dakika boyunca sorguya cevap vermezse süreç öldürülür ve konteyner ~20 saniyede yeniden açılır (testte 75 sn). Çökme durumunda Docker zaten yeniden başlatır.
- **Log döndürme:** `games_mp.log` ve `console_mp_server.log` 20 MB'ı geçince açılışta `.1` uzantısıyla kenara alınır.
- **Oyundan atılmaya karşı:** `sv_timeout 240` (4 dk sessizlikten önce atmaz), `g_inactivity 0` (AFK atma kapalı), `sv_allowDownload 0` (stok haritalar, indirme yok).
- **Portlar yalnızca IPv4'te yayınlanıyor:** IPv6 trafiği Docker proxy'sinden geçip "iç ağ" gibi görünür ve rate-limit'i atlatırdı.

## Ortam değişkenleri (Dokploy → Environment)

| Değişken | Zorunlu | Açıklama |
|---|---|---|
| `RCON_PASSWORD` | | En az 12 karakter. Boş bırakılırsa ilk açılışta rastgele üretilir ve `/config/rcon_password` dosyasına yazılır (okumak için: `docker exec <konteyner> cat /config/rcon_password`) |
| `SERVER_PASSWORD`, `SV_HOSTNAME`, `SV_MAXCLIENTS`, `G_GAMETYPE` | | Yalnızca ilk kurulumda kullanılır. Panel devreye girdikten sonra bu ayarlar panelden yönetilir; env'deki değerler yok sayılır |
| `PANEL_PASSWORD` | | Panel şifresi (yalnızca ilk kurulumda). Boşsa rastgele üretilir |
| `PANEL_DOMAIN` | | Panelin adresi, varsayılan `cod2.emirhankiziloglu.com` |
| `ENABLE_LEGACY_PROXIES` | | `1` (varsayılan) 1.2 için 28961, 1.0 için 28962 portunu açar |
| `SV_NOMASTER` | | `1` sunucuyu oyun içi listeden gizler |
| `CDKEY_AUTH` | | `0` (varsayılan): CD key doğrulaması tamamen kapalı, key fark etmeksizin herkes girer. `1`: Activision doğrulaması açık |

## Portlar

Oyun için yalnızca **UDP 28960** (1.3), **28961** (1.2 proxy) ve **28962** (1.0 proxy) gerekir. Panel, Dokploy'un Traefik'i üzerinden 80/443 portlarını kullanır; ayrıca port açılmaz.

## Volume'lar

- `cod2-gamedata` (salt okunur): `iw_00…iw_15.iwd` ve `localized_english_iw00…11.iwd` (≈3,4 GB). Localized dosyalar **zorunludur**, yoksa sunucu açılmaz.
- `cod2-config`: `main/server.cfg` (kalıcı, elle düzenlenir), `games_mp.log`, `console_mp_server.log`, `players/`.

### Oyun verisini sunucuya aktarma

```bash
# Windows'tan (Git Bash): yalnızca iwd'leri gönder
scp "/d/<CoD2 klasörü>/main/"{iw_*,localized_english_iw*}.iwd dokploy-server:/root/cod2-upload/
# Sunucuda: volume'a kopyala (uid 1000)
docker volume create cod2-gamedata
docker run --rm -v /root/cod2-upload:/src:ro -v cod2-gamedata:/dst alpine \
  sh -c 'cp /src/*.iwd /dst/ && chown -R 1000:1000 /dst'
```

> Not: Windows bind mount'u 32-bit motorla çalışmıyor (64-bit inode → "0 files in iwd files"). Bu yüzden Docker Desktop'ta da named volume kullanılıyor.

## Ayar değiştirme

Ayarları **web panelinden** değiştir. `server.cfg` panel tarafından üretilir; elle yapılan değişiklikler bir sonraki kayıtta üzerine yazılır.

RCON oyun içinden de kullanılabilir (konsol `~`):
```
/rcon login <RCON_PASSWORD>
/rcon status
/rcon g_gametype sd
/rcon map mp_carentan
/rcon map_rotate
/rcon kick <isim>   |  /rcon banClient <id>  |  /rcon addip <ip>
```

## Güvenlik notları

- Konteyner root olmayan kullanıcıyla çalışır: `read_only` kök dosya sistemi, `cap_drop: ALL`, `no-new-privileges`, 768 MB / 1,5 CPU / 128 pid limiti. Log'lar 10 MB × 5 dosyada döner.
- zk_libcod paket ve RCON isteklerini IP başına sınırlar. Testte 30 hızlı yanlış RCON denemesinin yarısı yanıtsız kaldı. Yine de RCON şifresi uzun ve rastgele olmalı. Docker'ın UDP port yayını kaynak IP'yi koruduğu için limit gerçek IP'lere uygulanır.
- getstatus/getinfo yanıtları küçüktür (amplifikasyon oranı düşük) ve rate-limit altındadır. Hacimsel DDoS'a karşı Cloudflare koruma sağlamaz (DNS Only, UDP), sağlayıcının (89.163.213.70) korumasına güvenilir.
- `sv_pure 1`: değiştirilmiş istemci dosyaları kabul edilmez. Stok iwd'lerin sunucudan indirilmesi engellidir.
- PunkBuster kapalıdır (servisi 2023'te kapandı).

## CD key / master server

- `cod2master.activision.com` (Demonware, 185.34.107.159) hâlâ çalışıyor. Heartbeat'ler gidiyor ve sunucu oyun içi listede görünür.
- **CD key doğrulaması varsayılan olarak kapalı** (`CDKEY_AUTH=0`):
  - `sv_noAuthorize 1`: sunucu bağlanan oyuncu için Activision'a hiç sormaz, challenge'ı hemen verir.
  - `sv_cracked 1`: yedek olarak master'dan "deny" gelse bile oyuncu kabul edilir.
  - Sonuç: key geçersiz, kopya veya başkasıyla aynı olsa da herkes girer; "CD Key is already in use" / "Invalid CD key" hataları sunucu tarafında oluşmaz.
  - Yan etkisi: tüm oyuncuların GUID'i 0 olur. Ban için GUID yerine IP kullan: `/rcon addip <ip>` (zk_libcod `g_banIPs`, en fazla 63 IP) ya da `/rcon kick <isim>`.
- Doğrulamayı geri açmak için Dokploy env'e `CDKEY_AUTH=1` yazıp Deploy et. Açıkken auth sunucusu yanıt vermezse zk_libcod 20 dakika yerine 5 saniye bekler.
- Sunucu, key doğrulaması kapalıyken de oyun içi listede (Activision master) görünmeye devam eder.

## Arkadaşlar nasıl bağlanır?

**En kolayı: davet linki.** Panelin Genel bakış sayfasında **Davet linkini kopyala**'ya bas ve linki arkadaşlarına gönder. Link açılınca:
- sunucunun durumunu ve kimlerin oyunda olduğunu,
- tek tıkla bağlanan bir kısayolu (`CoD2-baglan.bat`, şifre içinde),
- konsola yapıştırılacak tek satırı (`/password "…"; connect …`)

gösterir. Kısayol oyunu kayıt defterinden ya da bilinen klasörlerden bulur; bulamazsa oyunun klasörüne (`CoD2MP_s.exe`'nin yanına) konunca çalışır. Link sunucu şifresine bağlıdır: şifre panelden değiştirilince eski linkler kapanır, yenisini kopyalaman gerekir.

Elle bağlanmak için:

1. Call of Duty 2'yi **1.3** sürümüne güncelle (Steam sürümü zaten 1.3).
2. **Multiplayer**'ı başlat.
3. Konsolu aç (`~`, Türkçe klavyede `"` / `é` tuşu) ve yaz:
   ```
   /password <SUNUCU_ŞİFRESİ>
   /connect cod2.emirhankiziloglu.com:28960
   ```
   Ya da: **Join Game** → **New Favorite** → `cod2.emirhankiziloglu.com:28960`.
4. 1.2 kullanan `:28961`, 1.0 kullanan `:28962` portuna bağlanır.

GameRanger veya Radmin gerekmez. Sunucu internette doğrudan erişilebilir.
