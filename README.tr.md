# Modus

[English](README.md) | **Türkçe**

Markdown içinde tipli ve izlenebilir ifadeler. Deneysel bir projedir; "Modus" geçici bir addır.

Kod değişir. Kodu anlatan belgeler bunu fark etmez. Modus, bir Markdown dosyasındaki tek bir cümlenin hangi dosyalara dayandığını yazmanızı sağlar ve o dosyalar değişince size "bu cümleye yeniden bak" der.

Dil modeli ya da servis gerektirmez. Markdown dosyalarını ve çalışma dizinini okuyan tek bir komut satırı aracıdır.

## Tek örnekle fikir

Sıradan bir `ARCHITECTURE.md` şöyle der:

```markdown
- The API listens on port 8080.
```

Biri `server/config.go` içinde portu değiştirir. Cümle artık yanlıştır ve bunu kimseye haber veren bir şey yoktur.

Modus ile aynı satır, ne tür bir iddia olduğunu ve hangi dosyaya dayandığını da söyler:

```markdown
<!-- modus 0.1 -->

- @fact The API listens on port 8080.
  - watch: `server/config.go`
  - pin: 532c77150204
```

`server/config.go` değiştiğinde araç bu cümleyi raporlar:

```
$ modus stale
CHANGED  ARCHITECTURE.md:5  @fact The API listens on port 8080.
    watched files changed: `server/config.go` (1 file); pin 532c77150204, now b66bb84eb253
```

Dosya hâlâ sıradan Markdown'dır. Araç olsun olmasın, her yerde iç içe bir liste olarak görünür.

## Nasıl çalışır

1. **Siz işaretlersiniz.** `@fact`, `@must` ya da diğer beş kelimeden biriyle başlayan liste maddesi bir *ifadedir* (statement).
2. **Dosyaları gösterirsiniz.** `watch:` alt maddesi, ifadenin dayandığı dosyaları listeler.
3. **Araç bir parmak izi kaydeder.** `modus confirm` izlenen dosyaların özetini (hash) hesaplar ve ilk 12 hanesini `pin:` olarak yazar.
4. **Araç karşılaştırır.** `modus stale` dosyaların özetini yeniden hesaplar. Sonuç artık pin ile başlamıyorsa ifade `changed` durumundadır.
5. **Bir insan gözden geçirir.** Cümleyi okursunuz, yanlışsa düzeltirsiniz ve `modus confirm` komutunu yeniden çalıştırırsınız. Bu yeni pin'i yazar; değişiklik kod incelemesinde tek satırlık sıradan bir diff olarak görünür.

Modus bir cümlenin doğru olup olmadığına asla karar vermez. Her rapor "buna bak" demektir.

## Kurulum

macOS (Apple Silicon ve Intel) ve Linux (x86-64 ve ARM64):

```sh
curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | sh
```

Windows (x86-64 ve ARM64), PowerShell'de:

```powershell
irm https://github.com/dotlabshq/modus/releases/latest/download/install.ps1 | iex
```

Script, sisteminize uygun dosyayı [son sürümden](https://github.com/dotlabshq/modus/releases/latest) indirir, sürümün `SHA256SUMS` dosyasıyla karşılaştırır ve `~/.local/bin` dizinine, Windows'ta `%LOCALAPPDATA%\Programs\modus` dizinine koyar. Özet tutmazsa hiçbir şey kurmaz. Yönetici yetkisi istemez ve `PATH` ayarınızı değiştirmez; dizin `PATH` üzerinde değilse ne eklemeniz gerektiğini yazar. Sürümler sayfası henüz boşsa [kaynaktan derleyin](#derleme).

- **Güncelleme:** aynı komutu yeniden çalıştırın.
- **Kaldırma:** `modus` dosyasını (Windows'ta `modus.exe`) silin. Başka hiçbir şey yazılmamıştır.
- **Ayarlar**, ortam değişkeni olarak: `MODUS_VERSION` (örneğin `0.1.0`; varsayılan son sürümdür) ve `MODUS_INSTALL_DIR`. Örneğin:

  ```sh
  curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | MODUS_VERSION=0.1.0 MODUS_INSTALL_DIR="$HOME/bin" sh
  ```

- **Script kullanmadan:** sürümler sayfasından sisteminize uygun dosyayı ve `SHA256SUMS` dosyasını indirin, özeti karşılaştırın, dosyanın adını `modus` yapın ve çalıştırılabilir hale getirin. Dosyalar Apple ya da Microsoft tarafından imzalanmamıştır; tarayıcıyla indirilen bir kopya, siz izin verene kadar engellenebilir.

Özet, bozuk bir indirmeyi yakalar. Dosyayla aynı yerden geldiği için, sürümün kendisi değiştirilmişse sizi korumaz.

**Windows'ta satır sonları.** Pin, dosyanın baytlarını birebir kapsar. Git for Windows dosyaları alırken satır sonlarını çoğu zaman CRLF'ye çevirir; o zaman aynı dosya macOS ve Linux'takinden farklı pin verir ve `modus stale`, kimsenin değiştirmediği dosyalar yüzünden ifadeleri işaretler. Birden çok sistemde kullanılan bir depo bu çevirmeyi `.gitattributes` ile kapatmalıdır:

```gitattributes
* text=auto eol=lf
```

## Derleme

Go 1.21 ya da üstü yeterlidir, başka bağımlılık yoktur.

```sh
go build -o modus ./cmd/modus
go test ./...
```

`modus` dosyasını `PATH` üzerindeki bir dizine koyun ya da tam yoluyla çağırın.

## Kodlama ajanıyla kullanım

**Kısa yol: ajana tek bir link verin.** Projenizde şunu söyleyin:

> Bu projede bundan sonra Modus kullanacağız. Kurulu değilse kur. Detaylar burada: https://raw.githubusercontent.com/dotlabshq/modus/main/docs/AGENT-SETUP.md

Ajan, araç ve skill kurulu değilse kurar, proje için size bir plan gösterir; siz onaylayınca ifadeleri, `AGENTS.md` bölümünü ve CI adımını yazar. Commit atmaz. Sayfanın kendisi [`docs/AGENT-SETUP.md`](docs/AGENT-SETUP.md) (İngilizce); ajana ne söylendiğini görmek isterseniz önce onu okuyun.

**Aynısını elle yapmak** üç adım sürer: aracı kurun, ajana skill dosyasını verin ve depoda Modus kullanıldığını yazın.

**1. `modus`'u kurun:** [yukarıdaki](#kurulum) gibi. Ajanın aracı bulabildiğini `modus version` ile denetleyin.

**2. Ajana skill'i verin.** [`skills/modus/SKILL.md`](skills/modus/SKILL.md), tiplerin ne anlama geldiğini, değişiklikten önce ve sonra ne çalıştırılacağını ve ajanın neyi yapmaması gerektiğini anlatır. Claude Code'da bütün projeleriniz için:

```sh
mkdir -p ~/.claude/skills/modus
curl -fsSL https://raw.githubusercontent.com/dotlabshq/modus/main/skills/modus/SKILL.md -o ~/.claude/skills/modus/SKILL.md
```

Yalnızca tek bir depo için dosyayı o depoda `.claude/skills/modus/SKILL.md` yoluna koyup commit'leyin. `SKILL.md` dosyalarını okuyan başka bir ajan kullanıyorsanız onun skill dizinine koyun. Skill desteği olmayan bir ajan yalnızca 3. adımla da çalışabilir.

**3. Depoda ajana söyleyin.** Ajanınızın başlangıçta okuduğu dosyaya, örneğin `AGENTS.md` ya da `CLAUDE.md` dosyasına, şunu ekleyin:

```markdown
## Modus

Buradaki bazı Markdown dosyaları `<!-- modus 0.1 -->` ile başlar. İçlerindeki
ifadeler (`@fact`, `@must`, `@never`, `@decided`, ...) dayandıkları dosyaları
adıyla belirtir.

- İş planından önce `modus query --type must,never,decided` ve
  `modus query --watching <değişecek dosyalar>` çalıştır. Sonucu plana yaz.
- Değişiklikten sonra `modus stale` çalıştır. Listelenen her ifadeyi kodla
  karşılaştırarak oku. Yanlışsa düzelt, sonra `modus confirm DOSYA:SATIR` çalıştır.
- Push'tan önce `modus validate && modus stale --fail` temiz olmalı.
- Okumadığın ifadeyi asla onaylama; `pin` satırını asla elle değiştirme.
- `@must`, `@never` ve `@decided` ifadelerini yeniden yazma. Önce sor.
- İşin sonunda hangi ifadeleri onayladığını, düzelttiğini ya da açık
  bıraktığını söyle.
```

### Ne zaman ne çalıştırılır

| Aşama | Ajanın yapacağı |
| --- | --- |
| İş planından önce | `modus query --type must,never,decided` ve `modus query --watching <değişecek dosyalar>`. Plan, uyacağı kuralları ve işaretlenecek ifadeleri adıyla yazar. |
| Değişiklikten sonra | `modus stale`. Listelenen her ifadeyi gözden geçirir; düzeltir ya da onaylar. |
| Push'tan önce | `modus validate && modus stale --fail`. Kod, düzeltilen cümleler ve yeni pin'ler aynı commit'te olur. |
| CI'da | Aynı kontrol, bkz. [CI içinde](#ci-içinde). Ajan bir kuralı unutabilir, CI unutmaz. |

### Ajana ne söylemeli

Sohbette söylediğiniz şey o sohbetle birlikte biter. Yukarıdaki link Modus'u projenin kalıcı bir parçası yapar, çünkü ajan kuralları `AGENTS.md`'ye yazar.

Önce var olan dosyalara dokunmadan denemek için:

> modus skill'ini kullan. AGENTS.md'yi ve kodu oku; belirli dosyalara dayanan iddiaları AGENTS.modus.md adlı yeni bir dosyaya Modus ifadeleri olarak yaz. Var olan dosyaları değiştirme. İlk pin'i yazmadan önce her cümleyi kodla karşılaştır. AGENTS.md'de zaten yanlış olan yerleri listele. Commit atma.

Ayrı dosya, belgelerinize dokunmadan Modus'u denemenizi sağlar. Var olan bir belgeyi yerinde de işaretleyebilirsiniz; o zaman ajandan bunu isteyin.

Günlük işte 3. adım yeterlidir. Açıkça söylemek isterseniz:

> Başlamadan önce, değiştireceğin dosyalara bağlı kuralları ve ifadeleri modus ile bul. Bitince `modus stale` çıktısını gözden geçir; neyi onayladığını ve neyi düzelttiğini bana söyle.

Kodu değiştirmeden yalnızca belgeleri gözden geçirmek için:

> `modus stale` çalıştır. Her ifade için hâlâ kodla uyuşup uyuşmadığını ve nedenini söyle. Henüz hiçbir şeyi onaylama.

### Size kalan iş

Diff'teki yeni bir `pin`, "bu cümleyi dosyaların şu anki haliyle karşılaştırdım" demektir. Onu bir ajan yazdıysa bu, ajanın iddiasıdır. Kod incelemesinde bu satırlara bakın; özellikle de cümlenin kendisi değişmemişse.

## Adım adım deneme

Beş dakika sürer ve bütün komutları gösterir. Aşağıdaki çıktıların hepsi `--today 2026-11-27` ile yapılan gerçek bir çalıştırmadan kopyalanmıştır. Aracın çıktısı İngilizcedir.

### 1. Küçük bir proje kurun

```sh
mkdir -p demo/server demo/deploy && cd demo
printf 'package server\n\nconst Port = 8080\n' > server/config.go
printf 'FROM alpine:3.20\n' > deploy/Dockerfile
```

`ARCHITECTURE.md` dosyasını oluşturun:

```markdown
<!-- modus 0.1 -->

# Architecture

- @fact The API listens on port 8080.
  - source: server/config.go
  - watch: `server/config.go`
- @fact The image is based on Alpine.
  - watch: `deploy/**`
- @fact Our provider settles in two business days.
  - source: https://provider.example/docs/settlement
  - as_of: 2026-10-01
  - recheck: 90d
- @decided PostgreSQL is the primary database.
  - because: Strong transactional consistency.
  - until: Multi-region writes are required.
- @guess The system sustains 10,000 TPS.
- @unknown Maximum sustainable connection count.
- @must Every transaction is idempotent.
- @never Commit API credentials.
- @want Keep external dependencies to a minimum.
```

İlk satır olan `<!-- modus 0.1 -->`, Modus'u bu dosya için açar. Bu satırı taşımayan dosyalar yok sayılır.

### 2. Sözdizimini denetleyin

```
$ modus validate
ARCHITECTURE.md:7: warning W005: watch without pin; run: modus confirm ARCHITECTURE.md:5
ARCHITECTURE.md:8: warning W001: unsupported fact: no source and no check
ARCHITECTURE.md:9: warning W005: watch without pin; run: modus confirm ARCHITECTURE.md:8

1 document, 9 statements, 0 errors, 3 warnings
```

- **W005**: iki ifade dosya izliyor ama henüz parmak izleri yok.
- **W001**: bir `@fact` ne `source` ne de `check` veriyor; okuyan kişi bunun nereden geldiğini bilemez.

### 3. İlk parmak izlerini kaydedin

```
$ modus confirm --missing
confirmed ARCHITECTURE.md:5  pin 532c77150204
confirmed ARCHITECTURE.md:9  pin 2e3e6b8fd57a
```

Araç her `watch` satırının altına bir satır ekledi, başka hiçbir şeyi değiştirmedi. Üstüne bir satır eklendiği için ikinci ifade 8. satırdan 9. satıra kaydı:

```markdown
- @fact The API listens on port 8080.
  - source: server/config.go
  - watch: `server/config.go`
  - pin: 532c77150204
```

### 4. Her ifadenin durumuna bakın

```
$ modus stale --all
UNCHANGED  ARCHITECTURE.md:5  @fact The API listens on port 8080.
    watched files unchanged: `server/config.go` (1 file)
UNCHANGED  ARCHITECTURE.md:9  @fact The image is based on Alpine.
    watched files unchanged: `deploy/**` (1 file)
SCHEDULED  ARCHITECTURE.md:12  @fact Our provider settles in two business days.
    next review due 2026-12-30
UNTRACKED  ARCHITECTURE.md:16  @decided PostgreSQL is the primary database.
UNTRACKED  ARCHITECTURE.md:19  @guess The system sustains 10,000 TPS.
UNTRACKED  ARCHITECTURE.md:20  @unknown Maximum sustainable connection count.
UNTRACKED  ARCHITECTURE.md:21  @must Every transaction is idempotent.
UNTRACKED  ARCHITECTURE.md:22  @never Commit API credentials.
UNTRACKED  ARCHITECTURE.md:23  @want Keep external dependencies to a minimum.

9 statements: 2 unchanged, 1 scheduled, 6 untracked
0 statements need review.
```

`--all` olmadan `modus stale` yalnızca gözden geçirilmesi gereken ifadeleri listeler; bu durumda sadece son iki özet satırını basar.

### 5. Kodu değiştirin

```sh
sed -i 's/8080/9090/' server/config.go      # macOS: sed -i '' 's/8080/9090/' server/config.go
```

```
$ modus stale
CHANGED  ARCHITECTURE.md:5  @fact The API listens on port 8080.
    watched files changed: `server/config.go` (1 file); pin 532c77150204, now b66bb84eb253

9 statements: 1 changed, 1 unchanged, 1 scheduled, 6 untracked
1 statement needs review.
```

Alpine ifadesi raporlanmadı, çünkü `deploy/` altında hiçbir şey değişmedi. Belgenin tamamını değil tek tek ifadeleri izlemenin amacı budur.

### 6. Gözden geçirin ve onaylayın

Cümleyi okuyun. Artık yanlış, o yüzden 9090 diyecek şekilde düzeltin. Sonra gözden geçirdiğinizi kaydedin:

```
$ modus confirm ARCHITECTURE.md:5
confirmed ARCHITECTURE.md:5  pin b66bb84eb253

$ modus stale
9 statements: 2 unchanged, 1 scheduled, 6 untracked
0 statements need review.
```

`confirm`, `stale` komutunun yazdığı konumu `DOSYA:SATIR` biçiminde alır. Değişen bütün ifadeleri tek seferde onaylayan bir komut bilerek yoktur: onay, her cümle için ayrı verilen bir karar olmalıdır.

### 7. Tarihe göre gözden geçirme

Sağlayıcı ile ilgili ifade bir dosyaya bağlanamaz, bu yüzden tarih kullanır. `as_of: 2026-10-01` ile `recheck: 90d` birlikte 2026-12-30 vade tarihini verir. O tarihten sonra:

```
$ modus stale --today 2027-01-05
OVERDUE  ARCHITECTURE.md:12  @fact Our provider settles in two business days.
    review was due 2026-12-30 (6 days ago)

9 statements: 1 overdue, 2 unchanged, 6 untracked
1 statement needs review.
```

`modus confirm ARCHITECTURE.md:12` komutu `as_of` değerini bugüne çeker ve 90 günü yeniden başlatır.

### 8. İfadeleri bulun

```
$ modus query --type must,never
ARCHITECTURE.md:21  @must     Every transaction is idempotent.
ARCHITECTURE.md:22  @never    Commit API credentials.
```

`--state` izleme durumuna göre süzer, örneğin `modus query --state changed,overdue`. `modus export` ise başka araçlar için her şeyi JSON olarak basar.

### 9. Bir dosyayı değiştirmeden önce sorun

`stale`, bir değişikliğin neyi güvenilmez kıldığını iş işten geçtikten sonra söyler. `query --watching` aynı soruyu önceden yanıtlar: bu dosyaya hangi ifadeler bağlı?

```
$ modus query --watching server/config.go
ARCHITECTURE.md:5  @fact     The API listens on port 8080.

$ modus query --watching deploy/compose.yaml
ARCHITECTURE.md:9  @fact     The image is based on Alpine.
```

İkinci dosya henüz yok. Yanıt `deploy/**` kalıbından gelir; yani oluşturmak üzere olduğunuz bir dosyayı da sorabilirsiniz. Bir dizin, altındaki bütün dosyaların yerine geçer. Bu, bir kodlama ajanının düzenlemeye başlamadan önce çalıştırdığı sorgudur: doğru kalması gereken cümleleri alır.

Depoda `testdata/demo` altında hazır bir örnek de var. `confirm` dosyaları yeniden yazdığı için denemeden önce kopyalayın:

```sh
cp -r testdata/demo /tmp/demo && cd /tmp/demo && modus stale --all
```

## İfade yazmak

### Yedi tip

İfade, metni `@` ve aşağıdaki kelimelerden biriyle (küçük harfle) başlayan liste maddesidir:

| Tip | Ne için | Örnek |
| --- | --- | --- |
| `@fact` | bilindiğini öne sürdüğünüz bir şey | `- @fact Backups are encrypted at rest.` |
| `@guess` | inandığınız ama doğrulamadığınız bir şey | `- @guess The system sustains 10,000 TPS.` |
| `@unknown` | bilmediğiniz bir şey | `- @unknown Maximum sustainable connection count.` |
| `@must` | bir zorunluluk | `- @must Every transaction is idempotent.` |
| `@never` | bir yasak | `- @never Commit API credentials.` |
| `@want` | bir tercih ya da hedef | `- @want Keep external dependencies to a minimum.` |
| `@decided` | seçenekler arasından yapılmış bir seçim | `- @decided PostgreSQL is the primary database.` |

Birden fazlası uyuyorsa, sırayla ilk uyanı alın:

1. Okuyanın ne yapacağını kısıtlıyor mu? `@must` ya da `@never`.
2. Seçenekler arasından mı seçildi? `@decided`.
3. Bir tercih ya da hedef mi? `@want`.
4. Bilmiyor musunuz? `@unknown`.
5. Doğrulamadan mı inanıyorsunuz? `@guess`.
6. Hiçbiri değilse `@fact`.

Tip, yazarın ne beyan ettiğini kaydeder. Bir `@fact` yine de yanlış ya da eskimiş olabilir.

### Alanlar

Alanlar, ifadenin hemen altındaki alt maddelerdir ve `anahtar: değer` biçiminde yazılır. Hepsi isteğe bağlıdır; çoğu ifadenin hiçbirine ihtiyacı yoktur.

| Alan | Hangi soruyu yanıtlar | Örnek |
| --- | --- | --- |
| `because` | Neden? | `- because: Providers retry webhooks.` |
| `source` | Bu bilgi nereden geliyor? | `- source: ./audits/2026-q2-security.md` |
| `by` | Kim beyan etti ya da karar verdi? | `- by: Architecture team` |
| `watch` | Hangi dosyalar değişirse buna yeniden bakmak gerekir? | ``- watch: `infra/backup/**`, `terraform/storage.tf` `` |
| `pin` | En son hangi içeriğe göre gözden geçirildi? | `- pin: 532c77150204` (araç yazar) |
| `check` | Yeniden nasıl doğrulanır? | `- check: Read the encryption block in the storage module.` |
| `as_of` | En son hangi tarihte gözden geçirildi? | `- as_of: 2026-10-01` (araç günceller) |
| `recheck` | Ne sıklıkta gözden geçirilmeli? | `- recheck: 90d` |
| `until` | Hangi koşulda geçerliliğini yitirir? | `- until: Multi-region writes are required.` |

`check`, `source` ve `until` düz metindir. Araç bunları asla çalıştırmaz, açmaz ya da değerlendirmez.

### İzleme kalıpları (watch)

Kalıplar deponun köküne göre yazılır ve virgülle ayrılır. Markdown'da `*` vurgu anlamına geldiği için kalıpları ters tırnak içinde yazın.

| Kalıp | Neyle eşleşir |
| --- | --- |
| `` `server/config.go` `` | yalnızca o dosya |
| `` `server/*.go` `` | doğrudan `server/` içindeki `.go` dosyaları |
| `` `server/**` `` ya da `` `server/` `` | `server/` altındaki her şey |
| `` `**/*.sql` `` | en üst düzey dahil her derinlikteki `.sql` dosyaları |
| `` `docs/??.md` `` | `docs/en.md`, `docs/tr.md` |

`[a-z]` gibi karakter sınıfları yoktur. Kalıp `/` ile başlayamaz ve `..` içeremez.

İyi bir `watch` dardır. Fazla geniş olursa ifade ilgisiz değişikliklerde de raporlanır. Her şey hakkındaki bir iddia ("bütün endpoint'ler kimlik doğrulama ister") bir yol listesiyle kapsanamaz, çünkü başka yerdeki yeni bir dosya onu yanlış hâle getirebilir.

### Aracın okurken uyduğu kurallar

- Açma satırı `<!-- modus 0.1 -->` boş olmayan ilk satır olmalıdır. Öncesinde YAML front matter bulunabilir.
- İşaret (`@fact` gibi), liste işaretiyle (`-`, `*`, `+`, `1.` ya da `1)`) aynı satırda olmalıdır.
- Uzun metin sonraki satırlarda devam edebilir.
- Alanlar, ifadenin hemen altındaki liste maddeleri olmalıdır.
- İfadeler iç içe olmaz. Başka bir ifadenin altındaki `@fact` uyarıyla yok sayılır.
- Kod blokları, HTML yorumları ve alıntı blokları atlanır; içlerindeki örnekler ifade olarak okunmaz.
- `@Fact` ve `@fact:` hatadır (E001). `@todo` gibi bilinmeyen bir kelime uyarıdır (W002).

```
$ modus validate BAD.md
BAD.md:3: error E001: malformed annotation @Fact: write @fact (lower case, no colon)
BAD.md:4: warning W002: unknown annotation @todo is not a Modus type
BAD.md:5: warning W001: unsupported fact: no source and no check
```

Bir tuzak: kod bloğunu liste işaretinin bulunduğu satırda başlatmayın (yani `- ` ve ardından üç ters tırnak içeren bir satır yazmayın). Araç bunu kod bloğu saymaz, sonra kapanış satırını yanlış okur ve dosyanın geri kalanını atlar. Kod bloğunu kendi satırında başlatın. `modus validate` böyle bir satırı W007 uyarısıyla işaretler.

## Durumlar

`modus stale` her ifadeye `watch` alanından bir durum, `recheck` alanından bir durum ya da `untracked` verir.

| Durum | Anlamı | Gözden geçirme gerekir mi |
| --- | --- | --- |
| `unchanged` | izlenen dosyalar pin ile uyuşuyor | hayır |
| `changed` | izlenen dosyalar artık pin ile uyuşmuyor | evet |
| `scheduled` | gözden geçirme tarihi gelecekte | hayır |
| `overdue` | gözden geçirme tarihi bugün ya da geçmişte | evet |
| `indeterminate` | belirlenemiyor: henüz pin yok, hiçbir dosya eşleşmiyor ya da bir alanda hata var | evet |
| `untracked` | ifadede ne `watch` ne `recheck` var | hayır |

`unchanged` yalnızca izlenen dosyaların değişmediği anlamına gelir. Kalıbın dışındaki dosyalar hakkında hiçbir şey söylemez.

## Komutlar

| Komut | Amaç |
| --- | --- |
| `modus validate [yollar]` | Sözdizimi ve alan sorunlarını raporlar. Hata varsa 1 ile çıkar; `--strict` uyarılarda da başarısız olur. |
| `modus query --type T --state S [yollar]` | İfadeleri tipe ve izleme durumuna göre listeler. |
| `modus query --watching YOL,... [yollar]` | `watch` alanı verilen dosyalarla eşleşen ifadeleri, dosyaları değiştirmeden önce listeler. |
| `modus stale [yollar]` | Gözden geçirilmesi gereken ifadeleri listeler. `--all` hepsini listeler. `--fail`, gözden geçirilecek ifade ya da hatalı belge varsa 1 ile çıkar. |
| `modus confirm DOSYA:SATIR` | Bir ifadenin mevcut dosyalara göre gözden geçirildiğini kaydeder. |
| `modus confirm --missing [yollar]` | `watch` alanı olup `pin` alanı olmayan ifadelere ilk pin'i yazar. |
| `modus export [yollar]` | Her şeyi JSON olarak verir. |

- **Yollar** Markdown dosyaları ya da dizinlerdir. Varsayılan, bulunulan dizindir. `.git`, `node_modules`, `vendor` ve `testdata` adlı dizinler, adlarını açıkça vermediğiniz sürece atlanır.
- **`--root DIR`** izleme kalıplarının göreli olduğu dizini belirler. Varsayılan, içinde bulunulan git çalışma ağacıdır; yoksa bulunulan dizindir.
- **`--today YYYY-MM-DD`** `recheck` için kullanılan tarihi belirler. Varsayılan, UTC'ye göre bugündür.
- **`--format`** `text` ya da `json` olabilir; `stale` ayrıca `markdown` kabul eder.
- **Çıkış kodu**: 0 başarı; 1 bulgu var (`validate` hata buldu ya da `stale --fail` gözden geçirilecek ifade buldu); 2 kullanım ya da giriş/çıkış hatası.

Tam liste için `modus help` komutunu çalıştırın.

## CI içinde

`modus stale --fail`, gözden geçirilmesi gereken bir ifade varsa 1 ile çıkar. Böylece izlenen bir dosyayı değiştiren pull request, aynı pull request içinde ya cümleyi güncellemek ya da onaylamak zorunda kalır.

```yaml
- name: Install modus
  run: |
    curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | MODUS_VERSION=0.1.0 MODUS_INSTALL_DIR="$RUNNER_TEMP/modus" sh
    echo "$RUNNER_TEMP/modus" >> "$GITHUB_PATH"

- name: Validate Modus documents
  run: modus validate

- name: Report statements that need review
  if: always()
  run: modus stale --format markdown >> "$GITHUB_STEP_SUMMARY"

- name: Fail on statements that need review
  run: modus stale --fail
```

`--format markdown`, iş özeti ya da pull request yorumu için uygun bir tablo basar:

```markdown
### Modus: 1 statement needs review

| State | Statement | Location | Detail |
| --- | --- | --- | --- |
| changed | `@fact` The API listens on port 8080. | `ARCHITECTURE.md:5` | watched files changed: `server/config.go` (1 file); pin 532c77150204, now b66bb84eb253 |

_Modus reports that a statement should be reviewed. It does not decide whether the statement is true._
```

Bu deponun kendi iş akışı `.github/workflows/ci.yml` dosyasındadır; o, aracı kurmak yerine derler.

## Pin nasıl hesaplanır

Pin, izlenen dosyalar üzerinden hesaplanan bir SHA-256 özetinin başlangıcıdır; yani git geçmişine bağlı değildir. Rebase ya da squash merge sonrasında da geçerli kalır ve git deposu olmayan bir dizinde de çalışır.

1. Kalıpların eşleştiği dosyalar yola göre sıralanır.
2. Her dosyanın SHA-256 özeti alınır.
3. Her dosya için bir satır yazılır: özet, iki boşluk, yol.
4. Bu listenin SHA-256 özeti alınır. Pin, ilk 12 hanedir.

Bunu kabukta kendiniz de hesaplayabilirsiniz; `a` ve `b` dosyaları için:

```sh
for f in a b; do printf '%s  %s\n' "$(sha256sum "$f" | cut -d' ' -f1)" "$f"; done | sha256sum | cut -d' ' -f1
```

macOS'ta `sha256sum` yerine `shasum -a 256` kullanın.

Araç, bir git deposunda izlenen (tracked) dosyaları ve yok sayılmamış (ignore edilmemiş) yeni dosyaları dikkate alır. Git deposu dışında kökün altındaki bütün dosyalara bakar. Sembolik bağlantılar ve ifadenin bulunduğu belgenin kendisi hesaba katılmaz.

## Ne değildir

- Bir ifadenin doğru olup olmadığına karar vermez. İfadenin gözden geçirilmesi gerektiğini raporlar.
- Bir ifadeye yetki vermez. `@must` bir tiptir, okuyana verilmiş bir komut değildir. Dosyaya yazabilen herkes `@must` yazabilir.
- Belgede adı geçen hiçbir şeyi çalıştırmaz ve prompt injection'ı engellemez. Başlattığı tek program, dosyaları listelemek için `git`'tir.
- Düz yazıyla yazılmış kuralları bulmaz. `modus query --type must,never` yalnızca işaretlenmiş olanları döndürür.
- Cümleyi okumadan `pin` güncellemek bulguyu gizler. Bu düzenleme kod incelemesinde görünür; onu engelleyen başka bir şey yoktur.

Herhangi bir iş için güvenmeden önce `SPEC.md` bölüm 10'u okuyun.

## Durum

Bu bir araştırma prototipidir.

- **Ölçülmedi.** İfade düzeyinde izlemenin eskimiş belgeleri işe yarar bir oranda, katlanılabilir sayıda yanlış alarmla ve katlanılabilir bir bakım maliyetiyle yakalayıp yakalamadığı bilinmiyor. Bunun nasıl ölçüleceğini `docs/EXPERIMENT.md` anlatır. Sonuç kötü çıkarsa proje durmalıdır.
- **Bilinen kusurlar.** Bağımsız bir test geçişi 1 kritik, 13 büyük ve 9 küçük kusur ile şartnamede (SPEC) 30 boşluk buldu. Kritik olan ile büyüklerden yedisi düzeltildi; kalanlar açık. Ayrıntılar `docs/TEST-REPORT.md` dosyasındadır. Bir kullanıcının en çok karşılaşabileceği kusur:
  - macOS'ta ayrık (decomposed) aksanlı dosya adları, git deposu içinde ve dışında farklı pin verir.
- **Platformlar.** Testler her değişiklikte Linux, macOS ve Windows'ta çalışır.
- **`go install` henüz yok.** Go modülünün adı `modus`; bu, Go'nun indirebileceği bir yol değil. Kurulum script'ini kullanın ya da depodan derleyin.

## Dizin yapısı

| Yol | İçerik |
| --- | --- |
| `SPEC.md` | Biçim ve aracın davranışı. Bağlayıcı metin. |
| `AGENTS.md` | Bu projenin kuralları ve açık soruları; Modus ile yazılmıştır. |
| `docs/ROADMAP.md` | 0.1'de neler var, sırada ne öneriliyor, neler bilerek dışarıda bırakıldı. |
| `docs/TESTING.md` | Bağımsız test yapacak kişi ya da yapay zekâ ajanı için görev tanımı. |
| `docs/TEST-REPORT.md` | İlk bağımsız test geçişinin sonucu. |
| `docs/AGENT-SETUP.md` | Kodlama ajanına verilecek sayfa: eksik olanı kurar ve Modus'u projeye ekler (İngilizce). |
| `docs/EXPERIMENT.md` | Projenin devam edip etmeyeceğine karar verecek deney. |
| `skills/modus/SKILL.md` | Modus kullanan bir depoda çalışan kodlama ajanı için talimatlar. |
| `install.sh`, `install.ps1` | Kurulum script'leri; her sürümle birlikte `.github/workflows/release.yml` yayımlar. |
| `cmd/modus`, `internal/` | Referans uygulama. |
| `testdata/conformance` | Beklenen sonuçları elle yazılmış ayrıştırma (parsing) örnekleri. |
| `testdata/tracking` | Özetleri `sha256sum` ile hesaplanmış örnek depo. |
| `testdata/demo` | Aracı denemek için küçük, uydurma bir depo. |

## Lisans

MIT, bkz. [`LICENSE`](LICENSE).

## Çeviriler

Esas metin `README.md` dosyasıdır. Çeviri, onun yanında duran `README.<dil kodu>.md` adlı bir dosyadır ve her README'nin başlığının altındaki satırdan bağlantı verilir. Örnek çıktılar İngilizce kalır, çünkü araç böyle basar.
