package shell

import (
	"fmt"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
)

// trayStrings is the tray menu copy for one language (the tray lives in Go,
// outside the React i18n).
type trayStrings struct {
	connect, disconnect, dpi, open, settings, quit, update string // update: "%s" is the tag
	install                                                string // "%s" is the tag; builds that update themselves
	proxyOn, proxyOff                                      string
	fakeSNIOn                                              string
	checkUpdate, upToDate, checkFailed                     string
	disconnectQ                                            string // "%d" is the LAN device count
	status                                                 map[app.Status]string
}

var trayLangs = map[string]trayStrings{
	"vi": {
		connect: "Kết nối", disconnect: "Ngắt kết nối", dpi: "Vượt DPI", open: "Mở Ghostline", settings: "Cài đặt…", quit: "Thoát",
		update: "Có bản mới %s ↗", install: "Cập nhật lên %s…", proxyOn: "Proxy: bật", proxyOff: "Proxy: tắt", fakeSNIOn: "Fake SNI: bật",
		checkUpdate: "Kiểm tra cập nhật", upToDate: "Đã là bản mới nhất", checkFailed: "Không kiểm tra được cập nhật",
		disconnectQ: "%d thiết bị trong mạng đang dùng DNS của máy này và sẽ mất mạng. Vẫn ngắt kết nối?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Chưa bảo vệ", app.StatusConnecting: "Đang kết nối", app.StatusProtected: "Đã bảo vệ",
			app.StatusDegraded: "Suy giảm", app.StatusDisconnecting: "Đang ngắt", app.StatusError: "Lỗi",
		},
	},
	"en": {
		connect: "Connect", disconnect: "Disconnect", dpi: "DPI bypass", open: "Open Ghostline", settings: "Settings…", quit: "Quit",
		update: "New version %s ↗", install: "Update to %s…", proxyOn: "Proxy: on", proxyOff: "Proxy: off", fakeSNIOn: "Fake SNI: on",
		checkUpdate: "Check for updates", upToDate: "Up to date", checkFailed: "Could not check for updates",
		disconnectQ: "Devices on your network using this PC's DNS: %d. They will lose the internet. Disconnect anyway?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Unprotected", app.StatusConnecting: "Connecting", app.StatusProtected: "Protected",
			app.StatusDegraded: "Degraded", app.StatusDisconnecting: "Disconnecting", app.StatusError: "Error",
		},
	},
	"zh": {
		connect: "连接", disconnect: "断开连接", dpi: "绕过 DPI", open: "打开 Ghostline", settings: "设置…", quit: "退出",
		update: "新版本 %s ↗", install: "更新至 %s…", proxyOn: "代理：开启", proxyOff: "代理：关闭", fakeSNIOn: "Fake SNI：开启",
		checkUpdate: "检查更新", upToDate: "已是最新版本", checkFailed: "无法检查更新",
		disconnectQ: "局域网中有 %d 台设备正在使用本机 DNS，断开后它们将断网。仍要断开连接吗？",
		status: map[app.Status]string{
			app.StatusDisconnected: "未受保护", app.StatusConnecting: "正在连接", app.StatusProtected: "已受保护",
			app.StatusDegraded: "性能下降", app.StatusDisconnecting: "正在断开", app.StatusError: "错误",
		},
	},
	"ru": {
		connect: "Подключить", disconnect: "Отключить", dpi: "Обход DPI", open: "Открыть Ghostline", settings: "Настройки…", quit: "Выход",
		update: "Новая версия %s ↗", install: "Обновить до %s…", proxyOn: "Прокси: вкл.", proxyOff: "Прокси: выкл.", fakeSNIOn: "Fake SNI: вкл.",
		checkUpdate: "Проверить обновления", upToDate: "Установлена последняя версия", checkFailed: "Не удалось проверить обновления",
		disconnectQ: "Устройств в сети, использующих DNS этого ПК: %d. Они потеряют доступ в интернет. Всё равно отключить?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Не защищено", app.StatusConnecting: "Подключение", app.StatusProtected: "Защищено",
			app.StatusDegraded: "Снижено", app.StatusDisconnecting: "Отключение", app.StatusError: "Ошибка",
		},
	},
	"zh-TW": {
		connect: "連線", disconnect: "中斷連線", dpi: "繞過 DPI", open: "開啟 Ghostline", settings: "設定…", quit: "結束",
		update: "新版本 %s ↗", install: "更新至 %s…", proxyOn: "代理伺服器：開啟", proxyOff: "代理伺服器：關閉", fakeSNIOn: "Fake SNI：開啟",
		checkUpdate: "檢查更新", upToDate: "已是最新版本", checkFailed: "無法檢查更新",
		disconnectQ: "區域網路中有 %d 台裝置正在使用本機 DNS，中斷後它們將失去網路連線。仍要中斷連線嗎？",
		status: map[app.Status]string{
			app.StatusDisconnected: "未受保護", app.StatusConnecting: "正在連線", app.StatusProtected: "已受保護",
			app.StatusDegraded: "效能下降", app.StatusDisconnecting: "正在中斷連線", app.StatusError: "錯誤",
		},
	},
	"es": {
		connect: "Conectar", disconnect: "Desconectar", dpi: "Evasión DPI", open: "Abrir Ghostline", settings: "Configuración…", quit: "Salir",
		update: "Nueva versión %s ↗", install: "Actualizar a %s…", proxyOn: "Proxy: activado", proxyOff: "Proxy: desactivado", fakeSNIOn: "Fake SNI: activado",
		checkUpdate: "Buscar actualizaciones", upToDate: "Actualizado", checkFailed: "No se pudieron buscar actualizaciones",
		disconnectQ: "Dispositivos en tu red que usan el DNS de este equipo: %d. Perderán el acceso a internet. ¿Desconectar de todos modos?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Sin protección", app.StatusConnecting: "Conectando", app.StatusProtected: "Protegido",
			app.StatusDegraded: "Degradado", app.StatusDisconnecting: "Desconectando", app.StatusError: "Error",
		},
	},
	"de": {
		connect: "Verbinden", disconnect: "Trennen", dpi: "DPI-Umgehung", open: "Ghostline öffnen", settings: "Einstellungen…", quit: "Beenden",
		update: "Neue Version %s ↗", install: "Auf %s aktualisieren…", proxyOn: "Proxy: ein", proxyOff: "Proxy: aus", fakeSNIOn: "Fake SNI: ein",
		checkUpdate: "Nach Updates suchen", upToDate: "Auf dem neuesten Stand", checkFailed: "Update-Prüfung fehlgeschlagen",
		disconnectQ: "Geräte im Netzwerk, die das DNS dieses PCs nutzen: %d. Sie verlieren den Internetzugang. Trotzdem trennen?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Ungeschützt", app.StatusConnecting: "Verbindet", app.StatusProtected: "Geschützt",
			app.StatusDegraded: "Eingeschränkt", app.StatusDisconnecting: "Trennt", app.StatusError: "Fehler",
		},
	},
	"ja": {
		connect: "接続", disconnect: "切断", dpi: "DPI 回避", open: "Ghostline を開く", settings: "設定…", quit: "終了",
		update: "新バージョン %s ↗", install: "%s に更新…", proxyOn: "プロキシ: オン", proxyOff: "プロキシ: オフ", fakeSNIOn: "Fake SNI: オン",
		checkUpdate: "アップデートを確認", upToDate: "最新バージョンです", checkFailed: "アップデートを確認できませんでした",
		disconnectQ: "この PC の DNS を使用しているネットワーク上のデバイス: %d 台。切断するとインターネットに接続できなくなります。切断しますか？",
		status: map[app.Status]string{
			app.StatusDisconnected: "未保護", app.StatusConnecting: "接続中", app.StatusProtected: "保護中",
			app.StatusDegraded: "低下", app.StatusDisconnecting: "切断中", app.StatusError: "エラー",
		},
	},
	"ko": {
		connect: "연결", disconnect: "연결 해제", dpi: "DPI 우회", open: "Ghostline 열기", settings: "설정…", quit: "종료",
		update: "새 버전 %s ↗", install: "%s(으)로 업데이트…", proxyOn: "프록시: 켜짐", proxyOff: "프록시: 꺼짐", fakeSNIOn: "Fake SNI: 켜짐",
		checkUpdate: "업데이트 확인", upToDate: "최신 버전입니다", checkFailed: "업데이트를 확인할 수 없습니다",
		disconnectQ: "이 PC의 DNS를 사용 중인 네트워크 기기: %d대. 연결을 해제하면 인터넷이 끊깁니다. 그래도 해제하시겠습니까?",
		status: map[app.Status]string{
			app.StatusDisconnected: "보호 안 됨", app.StatusConnecting: "연결 중", app.StatusProtected: "보호됨",
			app.StatusDegraded: "성능 저하", app.StatusDisconnecting: "연결 해제 중", app.StatusError: "오류",
		},
	},
	"fr": {
		connect: "Connecter", disconnect: "Déconnecter", dpi: "Contournement DPI", open: "Ouvrir Ghostline", settings: "Paramètres…", quit: "Quitter",
		update: "Nouvelle version %s ↗", install: "Mettre à jour vers %s…", proxyOn: "Proxy : activé", proxyOff: "Proxy : désactivé", fakeSNIOn: "Fake SNI : activé",
		checkUpdate: "Vérifier les mises à jour", upToDate: "À jour", checkFailed: "Impossible de vérifier les mises à jour",
		disconnectQ: "Appareils du réseau utilisant le DNS de cet ordinateur : %d. Ils perdront l'accès à Internet. Déconnecter quand même ?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Non protégé", app.StatusConnecting: "Connexion", app.StatusProtected: "Protégé",
			app.StatusDegraded: "Dégradé", app.StatusDisconnecting: "Déconnexion", app.StatusError: "Erreur",
		},
	},
	"tr": {
		connect: "Bağlan", disconnect: "Bağlantıyı kes", dpi: "DPI aşma", open: "Ghostline'ı aç", settings: "Ayarlar…", quit: "Çıkış",
		update: "Yeni sürüm %s ↗", install: "%s sürümüne güncelle…", proxyOn: "Proxy: açık", proxyOff: "Proxy: kapalı", fakeSNIOn: "Fake SNI: açık",
		checkUpdate: "Güncellemeleri denetle", upToDate: "Güncel", checkFailed: "Güncellemeler denetlenemedi",
		disconnectQ: "Ağınızda bu bilgisayarın DNS'ini kullanan cihazlar: %d. İnternet bağlantıları kesilecek. Yine de bağlantı kesilsin mi?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Korunmuyor", app.StatusConnecting: "Bağlanıyor", app.StatusProtected: "Korunuyor",
			app.StatusDegraded: "Düşük performans", app.StatusDisconnecting: "Kesiliyor", app.StatusError: "Hata",
		},
	},
	"pt-BR": {
		connect: "Conectar", disconnect: "Desconectar", dpi: "Contorno de DPI", open: "Abrir Ghostline", settings: "Configurações…", quit: "Sair",
		update: "Nova versão %s ↗", install: "Atualizar para %s…", proxyOn: "Proxy: ativado", proxyOff: "Proxy: desativado", fakeSNIOn: "Fake SNI: ativado",
		checkUpdate: "Verificar atualizações", upToDate: "Atualizado", checkFailed: "Não foi possível verificar atualizações",
		disconnectQ: "Dispositivos na sua rede usando o DNS deste computador: %d. Eles perderão acesso à internet. Desconectar mesmo assim?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Desprotegido", app.StatusConnecting: "Conectando", app.StatusProtected: "Protegido",
			app.StatusDegraded: "Degradado", app.StatusDisconnecting: "Desconectando", app.StatusError: "Erro",
		},
	},
	"uk": {
		connect: "Підключити", disconnect: "Відключити", dpi: "Обхід DPI", open: "Відкрити Ghostline", settings: "Налаштування…", quit: "Вийти",
		update: "Нова версія %s ↗", install: "Оновити до %s…", proxyOn: "Проксі: увімк.", proxyOff: "Проксі: вимк.", fakeSNIOn: "Fake SNI: увімк.",
		checkUpdate: "Перевірити оновлення", upToDate: "Встановлено останню версію", checkFailed: "Не вдалося перевірити оновлення",
		disconnectQ: "Пристроїв у мережі, що використовують DNS цього ПК: %d. Вони втратять доступ до інтернету. Все одно відключити?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Не захищено", app.StatusConnecting: "Підключення", app.StatusProtected: "Захищено",
			app.StatusDegraded: "Знижено", app.StatusDisconnecting: "Відключення", app.StatusError: "Помилка",
		},
	},
	"ar": {
		connect: "اتصال", disconnect: "قطع الاتصال", dpi: "تجاوز DPI", open: "فتح Ghostline", settings: "الإعدادات…", quit: "إنهاء",
		update: "إصدار جديد %s ↗", install: "التحديث إلى %s…", proxyOn: "الوكيل: مُفعَّل", proxyOff: "الوكيل: مُعطَّل", fakeSNIOn: "Fake SNI: مُفعَّل",
		checkUpdate: "التحقق من التحديثات", upToDate: "مُحدَّث لآخر إصدار", checkFailed: "تعذّر التحقق من التحديثات",
		disconnectQ: "عدد الأجهزة على شبكتك التي تستخدم DNS هذا الجهاز: %d. ستفقد الاتصال بالإنترنت. هل تريد قطع الاتصال على أي حال؟",
		status: map[app.Status]string{
			app.StatusDisconnected: "غير محمي", app.StatusConnecting: "جارٍ الاتصال", app.StatusProtected: "محمي",
			app.StatusDegraded: "أداء منخفض", app.StatusDisconnecting: "جارٍ قطع الاتصال", app.StatusError: "خطأ",
		},
	},
}

func trayText(lang string) trayStrings {
	if t, ok := trayLangs[lang]; ok {
		return t
	}
	return trayLangs["en"]
}

func (t trayStrings) updateLabel(tag string) string { return fmt.Sprintf(t.update, tag) }

// installLabel names the menu item that opens the window's update button.
func (t trayStrings) installLabel(tag string) string { return fmt.Sprintf(t.install, tag) }

// disconnectAsk asks before a disconnect that cuts n LAN devices off.
func (t trayStrings) disconnectAsk(n int) string { return fmt.Sprintf(t.disconnectQ, n) }

func (t trayStrings) statusLabel(status app.Status) string {
	dot := "○"
	switch status {
	case app.StatusProtected:
		dot = "●"
	case app.StatusDegraded:
		dot = "◐"
	case app.StatusConnecting, app.StatusDisconnecting:
		dot = "◌"
	case app.StatusError:
		dot = "✕"
	}
	return dot + " " + brand.AppName + " · " + t.status[status]
}

// tooltip is the tray tooltip: status, a pending update, and Fake SNI
// while it decrypts traffic (spec 2B 9.2).
func (t trayStrings) tooltip(status app.Status, updateTag string, fakeSNI bool) string {
	tip := brand.AppName + " · " + t.status[status]
	if updateTag != "" {
		tip += " · " + t.updateLabel(updateTag)
	}
	if fakeSNI {
		tip += " · " + t.fakeSNIOn
	}
	return tip
}

func (t trayStrings) proxyLabel(on bool) string {
	if on {
		return t.proxyOn
	}
	return t.proxyOff
}
