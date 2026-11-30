package app

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/karabas/yakamoz/internal/author"
	"github.com/karabas/yakamoz/internal/comment"
	"github.com/karabas/yakamoz/internal/config"
	"github.com/karabas/yakamoz/internal/platform/ai"
	"github.com/karabas/yakamoz/internal/topic"
	"github.com/karabas/yakamoz/internal/uuid"
)

var seedAuthors = []struct {
	nickname string
	email    string
	bio      string
	language string
	role     author.Role
}{
	{nickname: "yakamoz", email: "yakamoz@example.com", bio: "Gece denizin üzerinde ay ışığının bıraktığı gümüş yansıma.", language: "tr", role: author.RoleAuthor},
	{nickname: "geceyazari", email: "gece@example.com", bio: "Night owl writing about cities, books and sea.", language: "en", role: author.RoleAuthor},
	{nickname: "marti", email: "marti@example.com", bio: "İstanbul'un tepelerinde dolaşan bir martı gibi yazıyorum.", language: "tr", role: author.RoleAuthor},
	{nickname: "elif", email: "elif@example.com", bio: "Şehirler, kahve ve küçük keşifler üzerine yazıyorum.", language: "tr", role: author.RoleAuthor},
	{nickname: "deniz", email: "deniz@example.com", bio: "Stories from the coast and beyond.", language: "en", role: author.RoleAuthor},
	{nickname: "atlas", email: "atlas@example.com", bio: "Reisen, Kultur und gute Gespräche.", language: "de", role: author.RoleAuthor},
	{nickname: "selin", email: "selin@example.com", bio: "Les livres et les lieux qui nous changent.", language: "fr", role: author.RoleAuthor},
	{nickname: "emre", email: "emre@example.com", bio: "Merak ettiklerimi paylaşmayı seviyorum.", language: "tr", role: author.RoleAuthor},
	{nickname: "maya", email: "maya@example.com", bio: "Ideas, observations, and everyday life.", language: "en", role: author.RoleAuthor},
	{nickname: "leo", email: "leo@example.com", bio: "Historias sobre cultura y viajes.", language: "es", role: author.RoleAuthor},
	{nickname: "reviewer", email: "reviewer@example.com", bio: "Reviews community submissions.", language: "en", role: author.RoleReviewer},
	{nickname: "admin", email: "admin@example.com", bio: "Manages the Yakamoz community.", language: "en", role: author.RoleAdmin},
}

// rich renders seed descriptions as HTML paragraphs, the format the rich-text editor produces.
func rich(paragraphs ...string) string {
	return "<p>" + strings.Join(paragraphs, "</p><p>") + "</p>"
}

func link(href, text string) string {
	return `<a href="` + href + `">` + text + `</a>`
}

var seedTopics = []struct {
	title       string
	description string
	language    string
	publish     bool
}{
	{title: "yakamoz", description: rich(
		"Yakamoz, ay ışığının gece denizin üzerinde bıraktığı gümüşsü yansımadır. Türkçenin en güzel kelimelerinden biri olarak kabul edilir ve karşılığı diğer dillerin çoğunda tek bir kelimeyle bulunmaz.",
		"Kelime çoğu zaman ay ışığının dalgalarda kırılmasını anlatır; yaz gecelerinde planktonların oluşturduğu mavimsi parıltı ise bilimsel olarak "+link("https://tr.wikipedia.org/wiki/Biyol%C3%BCminesans", "biyolüminesans")+" olarak adlandırılır. İki olay birbirine benzese de aynı şey değildir.",
		"Bir sahil kasabasında gece yarısı iskeleye oturup "+link("https://tr.wikipedia.org/wiki/Ay", "Ay")+"'ın suya çizdiği yolu izlemek, yakamoz kelimesinin neden bu kadar sevildiğini en iyi anlatan deneyimdir.",
	), language: "tr", publish: true},
	{title: "çay", description: rich(
		"Türk kültürünün vazgeçilmez içeceği çay, güne başlarken de misafir ağırlarken de sofranın ilk sırasındadır. İnce belli bardakta, tavşan kanı kıvamında, demli olanı makbuldür.",
		"Karadeniz kıyılarında yetişen "+link("https://tr.wikipedia.org/wiki/%C3%87ay", "çay")+", Türkiye'de kişi başına en çok tüketilen içeceklerden biridir. İki demlikle hazırlanması ve bardağın tepsiyle servis edilmesi bile başlı başına bir gelenektir.",
		"Bir bardak çay çoğu zaman bir sohbetin başlangıcıdır; bitmek bilmeyen ikinci ve üçüncü bardaklar ise o sohbetin ne kadar güzel gittiğinin işaretidir.",
	), language: "tr", publish: true},
	{title: "istanbul boğazı", description: rich(
		"İki kıtayı ayıran ve birleştiren su yolu: "+link("https://tr.wikipedia.org/wiki/%C4%B0stanbul_Bo%C4%9Faz%C4%B1", "İstanbul Boğazı")+". Vapur yolculukları, martılar ve simit eşliğinde dünyanın en güzel manzaralarından birine tanık olursunuz.",
		"Kıyısındaki yalılar, köprüler ve tarihi surlar yüzyıllardır şehrin hafızasını taşır. Sabah erken saatlerde Beşiktaş'tan Üsküdar'a geçerken puslu havada beliren siluet, şehre ilk kez gelenleri bile sessizleştirir.",
		"Boğaz'ı bir kez vapurdan, bir kez de kıyıdan yürüyerek görmek gerekir; çünkü aynı su yolu iki farklı hikâye anlatır.",
	), language: "tr", publish: true},
	{title: "gece yarısı kodlamak ve sabaha karşı çözülen o inatçı bug'lar", description: rich(
		"Herkes uyuduğunda açılan ikinci ekran, saat 03:00'te çözülen bug'ların gizemli dünyası. Gece yarısı kodlamanın kendine has bir sessizliği ve odağı vardır.",
		"Bildirimlerin susması, takvimin boşalması ve zihnin tek bir probleme kilitlenmesi sayesinde gündüz saatlerce süren işler birkaç dakikada çözülebilir. Takıldığınızda "+link("https://developer.mozilla.org/en-US/docs/Learn", "MDN Web Docs")+" gibi kaynaklar en iyi yol arkadaşıdır; çoğu zaman "+link("https://tr.wikipedia.org/wiki/Hata_ay%C4%B1klama", "hata ayıklama")+" bir dedektiflik işine dönüşür.",
		"Elbette bedeli de var: ertesi gün içilen fazladan kahve ve 'bu kodu ben mi yazdım?' diye sorduran sabah okumaları.",
	), language: "tr", publish: true},
	{title: "kapadokya'da gün doğarken sıcak hava balonlarıyla uçmak", description: rich(
		"Peri bacaları, sıcak hava balonları ve yeraltı şehirleriyle dünyada eşi benzeri olmayan bir coğrafya: "+link("https://tr.wikipedia.org/wiki/Kapadokya", "Kapadokya")+".",
		"Volkanik tüflerin binlerce yıl boyunca rüzgâr ve yağmurla aşınmasıyla oluşan vadiler, gün doğarken pembeden turuncuya renk değiştirir. Göreme, Uçhisar ve Ürgüp'te kayalara oyulmuş evler ve kiliseler bugün de gezilebilir.",
		"Gün doğmadan kalkıp balonlarla havalanmak biraz erken uyanmayı gerektirir; ama gökyüzünde yüzlerce rengârenk balonun aynı anda yükselişini izlemek bu bedele fazlasıyla değer.",
	), language: "tr", publish: true},
	{title: "göbeklitepe: insanlık tarihinin bilinen en eski tapınağı", description: rich(
		"İnsanlık tarihinin bilinen en eski tapınağı olarak anılan "+link("https://tr.wikipedia.org/wiki/G%C3%B6bekli_Tepe", "Göbeklitepe")+", yaklaşık 12.000 yıl önce, yani tarım ve yerleşik hayat henüz yaygınlaşmadan inşa edilmiş.",
		"T biçimli dev dikilitaşlar üzerindeki hayvan kabartmaları, avcı-toplayıcı toplulukların sanıldığından çok daha örgütlü olduğunu gösteriyor. Bu keşif, 'önce tarım, sonra tapınak' şeklindeki eski varsayımı tersine çevirdi.",
		"Şanlıurfa yakınlarındaki alan, 2018'den beri UNESCO Dünya Mirası Listesi'nde yer alıyor ve kazılar hâlâ sürüyor.",
	), language: "tr", publish: true},
	{title: "simit", description: rich(
		"Susamla kaplı, dışı çıtır içi yumuşak halka ekmek. "+link("https://tr.wikipedia.org/wiki/Simit", "Simit")+" sabah kahvaltısının da ara öğünün de en pratik çözümüdür.",
		"Peynir, çay veya bir dilim domatesle yenir; kimileri üzerine çikolata sürmeyi tercih eder. Fırından yeni çıkmış, sıcak simidin kokusu sokakta yürürken insanı durdurmaya yeter.",
		"Vapurda martılara atmak için de idealdir; ama yalnızca bir parça — yoksa tüm sürü peşinize düşer.",
	), language: "tr", publish: true},
	{title: "dolmuş", description: rich(
		"Ücretini öndeki yolcuya uzatıp 'şurada iner misiniz?' diye seslendiğiniz efsane toplu taşıma aracı: "+link("https://tr.wikipedia.org/wiki/Dolmu%C5%9F", "dolmuş")+".",
		"Adını 'dolu' gitmesinden alan bu sistemde araç yeterince yolcu toplayınca hareket eder, para üstü elden ele yolculara dağıtılır. Güzergâhı belli, durağı ise genellikle 'müsait bir yerde'dir.",
		"Kendine has kuralları ve sosyal dayanışmayı içeren bu küçük dünya, şehir hayatının en renkli ritüellerinden biri olarak yaşamaya devam ediyor.",
	), language: "tr", publish: true},
	{title: "kadıköy karaköy hattında vapur yolculuğu ve martılar", description: rich(
		link("https://tr.wikipedia.org/wiki/Kad%C4%B1k%C3%B6y", "Kadıköy")+"'den Karaköy'e uzanan 20 dakikalık hat, şehrin en ucuz ve en etkili meditasyonudur. Çay, simit, martılar ve Boğaz'ın serin rüzgârı.",
		link("https://tr.wikipedia.org/wiki/Vapur", "Vapur")+" güvertesinde korkuluğa yaslanmak, telefonu cebe koymak ve yalnızca suyun sesini dinlemek için en iyi bahanedir. Kış günü buğulu camlı salonda içilen sıcak çay ise başka bir keyiftir.",
		"Gün batımında yapılan seferler, şehrin ışıklarının suya düştüğü, fotoğraf makinelerinin yetersiz kaldığı ama hatıraların kalıcı olduğu seferlerdir.",
	), language: "tr", publish: true},
	{title: "deniz feneri", description: rich(
		"Karanlıkta gemilere yol gösteren yalnız bekçi: "+link("https://tr.wikipedia.org/wiki/Deniz_feneri", "deniz feneri")+". Edebiyatın en romantik metaforlarından biri olmasının sebebi, hem umudu hem de yalnızlığı aynı anda taşımasıdır.",
		"Fener bekçileri bir zamanlar haftalarca tek başlarına kalır, lambayı yakar ve sisli gecelerde çanı çalarlardı. Bugün çoğu fener otomatikleşmiş olsa da kıyıdaki beyaz kuleler hâlâ denizcilere yönünü bulduruyor.",
		"Bir fenerin ışığını uzaktan görmek, 'doğru yoldasın' diyen sessiz bir cümleyi okumak gibidir.",
	), language: "tr", publish: true},
	{title: "retro oyunlar", description: rich(
		"8-bit müzikler, şifreli seviyeleri ve kartuş üfleyerek çalıştırma ritüelleriyle "+link("https://tr.wikipedia.org/wiki/Video_oyunu", "video oyunlarının")+" altın çağı.",
		"Sınırlı hafıza ve basit grafiklerle yapılan oyunlar, fikir ve oynanış üzerine kurulmuştu. Aynı konsolun başında kardeşlerle sırayla oynanan bir macera, bugünün saatler süren çevrimiçi maçlarından çok farklı bir birliktelik sunuyordu.",
		"Bugün birçok klasik yeniden yayımlanıyor; ama kimse eski tüplü televizyonda, kablonun gevşemesiyle titreyen o görüntünün yerini tutamıyor.",
	), language: "tr", publish: true},
	{title: "sahaflarda tozlu raflar arasında kaybolmak", description: rich(
		"Tozlu raflar arasında kaybolmak: "+link("https://tr.wikipedia.org/wiki/Sahaf", "sahaflar")+", ikinci el kitapların yeni okurlarını beklediği küçük hazine odalarıdır.",
		"Kitabın sayfaları arasında unutulmuş bir otobüs bileti, kenara yazılmış bir not ya da ithaf cümlesi, kitabın daha önceki sahibinden bugüne uzanan görünmez bir mektuba dönüşür.",
		"Beyazıt'taki Sahaflar Çarşısı'ndan şehrin ücra köşelerindeki küçük dükkânlara kadar, her sahafın kendine özgü bir düzeni ve sahibine özgü bir hikâyesi vardır.",
	), language: "tr", publish: true},
	{title: "kalabalık bir şehirde yalnız kalabilmek üzerine", description: rich(
		"Kalabalık bir şehirde kendi sesini duyabilmek. "+link("https://tr.wikipedia.org/wiki/Yaln%C4%B1zl%C4%B1k", "Yalnızlık")+" bazen bir seçim, bazen bir zorunluluk, çoğu zaman da ikisinin arasında bir yerdir.",
		"Yalnız kalmak ile yalnız hissetmek aynı şey değildir. İlki dinlenmek ve düşünmek için fırsat olabilirken, ikincisi ihtiyaç duyulan bağların eksikliğine işaret eder.",
		"Bir kahve, bir yürüyüş ya da bir kitapla geçen sessiz akşamlar, kimi insan için şarj olmanın en güzel yoludur.",
	), language: "tr", publish: true},
	{title: "uzayın sonsuz karanlığında yalnız olmak mümkün mü", description: rich(
		"Milyarlarca yıldız, sonsuz olasılıklar. "+link("https://tr.wikipedia.org/wiki/Uzay", "Uzay")+" insanlığın en büyük merak konusu ve en büyük bilinmezidir.",
		"Gözlemlenebilir evrende yüz milyarlarca galaksi olduğu tahmin ediliyor; Samanyolu bunlardan yalnızca biri. Uzay araştırmaları ve güncel keşifler için "+link("https://www.nasa.gov", "NASA")+" gibi kurumların yayınlarını takip edebilirsiniz.",
		"Gece gökyüzüne bakıp bir yıldızın ışığının yüzlerce yıl önce yola çıktığını düşünmek, zamanın ve mesafenin ne kadar büyük olduğunu hatırlatır.",
	), language: "tr", publish: true},
	{title: "kahve", description: rich(
		link("https://tr.wikipedia.org/wiki/T%C3%BCrk_kahvesi", "Türk kahvesi")+" bir fincanı kırk yıl hatıra sahiptir. Falına bakılmayanı eksik kalır.",
		"Cezvede yavaş yavaş pişirilen kahve, köpüğüyle servis edilir; yanında bir bardak su ve bir lokum ile sunulması gelenektir. Telvesini bırakmak ve fincanı kapatmak, fal ritüelinin ilk adımıdır.",
		"UNESCO tarafından Somut Olmayan Kültürel Miras Listesi'ne alınan bu gelenek, bir fincan kahve ile yapılan sohbetin ne kadar derin olabileceğini hatırlatır.",
	), language: "tr", publish: true},
	{title: "nostalji", description: rich(
		"Siyah beyaz fotoğrafların, eski şarkıların ve kayıp eşyaların çağrıştırdığı buruk duygu: "+link("https://tr.wikipedia.org/wiki/Nostalji", "nostalji")+".",
		"Kelime Yunancada 'eve dönüş acısı' anlamına gelen sözcüklerden türemiştir. Bir zamanlar yaşanmış olanı özlemek, çoğu zaman o dönemi olduğundan daha güzel hatırlamayı da beraberinde getirir.",
		"Eski bir kasetin kapağını açmak ya da çocukluk sokağından geçmek, saniyeler içinde yıllar öncesine gitmeye yeter.",
	), language: "tr", publish: true},
	{title: "moonlight on water: the shimmering path across the sea at night", description: rich(
		"The Turkish word 'yakamoz' describes this sight — the shimmering path moonlight draws across the sea at night.",
		"It is easy to confuse it with "+link("https://en.wikipedia.org/wiki/Bioluminescence", "bioluminescence")+", the cold blue glow produced by tiny plankton. One is reflected light, the other is living light, and on rare summer nights you can see both at once.",
		"If you ever find yourself on a quiet beach after midnight, put your phone away and just watch. No translation will ever do it justice.",
	), language: "en", publish: true},
	{title: "night trains", description: rich(
		"Compartments, clacking rails, and cities that appear out of the dark. The "+link("https://en.wikipedia.org/wiki/Sleeper_train", "sleeper train")+" is still the most romantic way to cross a continent.",
		"You board in the evening, share a few stories with strangers, and fall asleep somewhere between two countries. By morning the window has become a different painting entirely.",
		"Flying is faster, but a night train gives you something no airline can: the feeling that the journey itself is the destination.",
	), language: "en", publish: true},
	{title: "taslak konu", description: rich(
		"Henüz yayınlanmamış bir konu. Yayına hazır olduğunda admin panelinden publish edilebilir.",
		"Taslaklar yalnızca yönetim ekranlarında görünür; bu sayede içerik yayınlanmadan önce rahatça düzenlenebilir ve çevirileri hazırlanabilir.",
	), language: "tr", publish: false},
	{title: "kayıp eşya", description: rich(
		"Bir türlü bulunamayan "+link("https://tr.wikipedia.org/wiki/%C3%87orap", "çorapların")+" ve kalemlerin gittiği gizemli boyut. Kimse nereye gittiklerini bilmiyor.",
		"Çamaşır makinesinin içinde, kanepenin altında ya da başka bir evrende; her şey için bir teori var ama hiçbirinin kanıtı yok.",
		"Tek çorap bulmak ise çoğu zaman, eşinin bulunmasından hemen önce atılmış olmanın sembolüdür.",
	), language: "tr", publish: false},
}

var seedTranslations = []struct {
	topicIndex  int
	language    string
	title       string
	description string
}{
	{0, "en", "Moonlight on the sea", rich(
		"Yakamoz is the silvery shimmer moonlight leaves on the sea at night.",
		"It is often confused with "+link("https://en.wikipedia.org/wiki/Bioluminescence", "bioluminescence")+", the cold blue glow of plankton. One is reflected light, the other is living light.",
		"Sit on a quiet pier after midnight, put your phone away and simply watch the path the moon draws on the water.",
	)},
	{0, "de", "Mondschein auf dem Meer", "Yakamoz ist der silbrige Schimmer, den das Mondlicht nachts auf dem Meer hinterlässt."},
	{0, "fr", "Clair de lune sur la mer", "Yakamoz désigne le reflet argenté du clair de lune sur la mer pendant la nuit."},
	{0, "es", "Luz de luna sobre el mar", "Yakamoz es el reflejo plateado que deja la luz de la luna en el mar por la noche."},
	{1, "en", "Turkish tea", rich(
		"A beloved drink in Turkish culture, traditionally served strong in a small tulip-shaped glass.",
		"Grown along the Black Sea coast, "+link("https://tr.wikipedia.org/wiki/%C3%87ay", "tea")+" is brewed in two stacked pots and served on a tray; the ritual is part of the tradition.",
		"A glass of tea is usually the start of a conversation, and the second and third glasses mean it is going well.",
	)},
	{1, "de", "Türkischer Tee", "Ein beliebtes Getränk der türkischen Kultur, traditionell stark in einem kleinen tulpenförmigen Glas serviert."},
	{2, "en", "The Bosphorus", rich(
		"The waterway connecting two continents, best enjoyed with ferries, seagulls, and simit.",
		"Its waterfront mansions, bridges and old fortifications carry the memory of the city. See the "+link("https://tr.wikipedia.org/wiki/%C4%B0stanbul_Bo%C4%9Faz%C4%B1", "Bosphorus")+" page for the history.",
		"Cross it once by ferry and once on foot along the shore; the same strait tells two different stories.",
	)},
	{2, "de", "Der Bosporus", "Die Wasserstraße zwischen zwei Kontinenten, am schönsten mit Fähren, Möwen und Simit."},
	{16, "tr", "suda ay ışığı", rich(
		"Yakamoz, geceleri ay ışığının denizde oluşturduğu gümüş renkli parıltıdır.",
		"Planktonların yaydığı mavi ışık olan "+link("https://tr.wikipedia.org/wiki/Biyol%C3%BCminesans", "biyolüminesans")+" ile karıştırılır; biri yansıyan, diğeri canlı bir ışıktır.",
		"Gece yarısı sessiz bir kıyıda telefonu bırakıp yalnızca izlemek yeter.",
	)},
	{17, "tr", "gece trenleri", rich(
		"Kompartımanlar, rayların ritmi ve karanlıktan çıkan şehirlerle kıtaları aşmanın en romantik yolu.",
		"Akşam trene binersiniz, yabancılarla birkaç hikâye paylaşırsınız ve iki ülke arasında bir yerde uykuya dalarsınız. Ayrıntılar için "+link("https://en.wikipedia.org/wiki/Sleeper_train", "sleeper train")+" sayfasına bakabilirsiniz.",
		"Uçmak daha hızlıdır ama gece treni, yolculuğun kendisinin varış noktası olduğunu hissettirir.",
	)},
}

var seedComments = []struct {
	language string
	body     string
}{
	{"tr", "Bu konu hakkında daha önce böyle düşünmemiştim."},
	{"en", "I had never thought about this topic from that angle."},
	{"de", "Ein spannendes Thema, über das ich gern mehr erfahren würde."},
	{"fr", "Un sujet intéressant qui mérite d'être exploré davantage."},
	{"es", "Un tema interesante sobre el que me gustaría saber más."},
}

// seedCommentCounts gives every seeded topic its own comment count (all above 15) so pagination can be exercised.
var seedCommentCounts = []int{24, 17, 31, 19, 35, 16, 28, 22, 33, 18, 26, 20, 30, 23, 34, 21, 29, 25, 32, 27}

func seed(ctx context.Context, cfg config.Config, logger *slog.Logger, authorRepo author.Repository, topicRepo topic.Repository, commentRepo comment.Repository) {
	authorService := author.NewService(authorRepo)
	topicService := topic.NewService(topicRepo, ai.Stub{}, cfg.DefaultLanguage, cfg.AITimeout)
	commentService := comment.NewService(commentRepo).WithTranslator(ai.Stub{}, cfg.AITimeout)

	authorIDs := make([]uuid.UUID, 0, len(seedAuthors))
	for _, value := range seedAuthors {
		created, err := authorService.Create(ctx, value.nickname, value.email, value.bio, value.language, value.role)
		if err != nil {
			logger.Warn("seed author failed", "nickname", value.nickname, "error", err)
			continue
		}
		authorIDs = append(authorIDs, created.ID)
	}
	if len(authorIDs) == 0 {
		return
	}

	topicIDs := make([]uuid.UUID, len(seedTopics))
	for i, value := range seedTopics {
		created, err := topicService.Create(ctx, value.title, value.description, value.language, authorIDs[i%len(authorIDs)])
		if err != nil {
			logger.Warn("seed topic failed", "title", value.title, "error", err)
			continue
		}
		topicIDs[i] = created.ID
		if value.publish {
			if _, err := topicService.SubmitForReview(ctx, created.ID); err != nil {
				logger.Warn("seed review failed", "title", value.title, "error", err)
			}
			if _, err := topicService.Publish(ctx, created.ID); err != nil {
				logger.Warn("seed publish failed", "title", value.title, "error", err)
			}
		}
	}

	for _, value := range seedTranslations {
		if value.topicIndex >= len(topicIDs) || topicIDs[value.topicIndex] == uuid.Nil {
			continue
		}
		if _, err := topicService.AddTranslation(ctx, topicIDs[value.topicIndex], value.language, value.title, value.description); err != nil {
			logger.Warn("seed translation failed", "topic_id", topicIDs[value.topicIndex], "language", value.language, "error", err)
		}
	}

	for i, topicID := range topicIDs {
		if topicID == uuid.Nil {
			continue
		}
		for j := 0; j < seedCommentCounts[i%len(seedCommentCounts)]; j++ {
			value := seedComments[j%len(seedComments)]
			commenter := authorIDs[(i+j+1)%len(authorIDs)]
			body := fmt.Sprintf("%s #%d: %s", seedTopics[i].title, j+1, value.body)
			if _, err := commentService.Create(ctx, topicID, commenter, value.language, body); err != nil {
				logger.Warn("seed comment failed", "topic_id", topicID, "language", value.language, "error", err)
			}
		}
	}
}
