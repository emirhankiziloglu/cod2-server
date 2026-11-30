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
docker/entrypoint.sh        config bootstrap, secrets.cfg, proxy, log tail
docker/healthcheck.sh       UDP getinfo
config/server.cfg           varsayılan ayarlar (ilk açılışta /config/main/server.cfg'ye kopyalanır)
docker-compose.yml          Dokploy (Compose) dosyası
docker-compose.local.yml    Docker Desktop testi
.github/workflows/build-deploy.yml
```

## Ortam değişkenleri (Dokploy → Environment)

| Değişken | Zorunlu | Açıklama |
|---|---|---|
| `RCON_PASSWORD` | | En az 12 karakter. Boş bırakılırsa ilk açılışta rastgele üretilir ve `/config/rcon_password` dosyasına yazılır (okumak için: `docker exec <konteyner> cat /config/rcon_password`) |
| `SERVER_PASSWORD` | | Oyuna giriş şifresi. Boş bırakılırsa sunucu herkese açık olur |
| `SV_HOSTNAME` | | Sunucu adı (`^1` gibi renk kodları geçerli) |
| `SV_MAXCLIENTS` | | Varsayılan 16 |
| `G_GAMETYPE` | | Başlangıç modu `tdm`, `dm` veya `sd` (rotasyon `server.cfg`'de) |
| `ENABLE_LEGACY_PROXIES` | | `1` (varsayılan) 1.2 için 28961, 1.0 için 28962 portunu açar |
| `SV_NOMASTER` | | `1` sunucuyu oyun içi listeden gizler |
| `CDKEY_AUTH` | | `0` (varsayılan): CD key doğrulaması tamamen kapalı, key fark etmeksizin herkes girer. `1`: Activision doğrulaması açık |

## Portlar

Yalnızca **UDP 28960** (1.3), **28961** (1.2 proxy) ve **28962** (1.0 proxy) gerekir. TCP portu ve Traefik kullanılmaz.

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

```bash
ssh dokploy-server
docker run --rm -it -v cod2-config:/c alpine vi /c/main/server.cfg
```
Sonra Dokploy'dan **Restart** et ya da RCON ile `exec server.cfg` çalıştır.

RCON (oyun konsolunda, `~`):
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
