package shell

import (
	"fmt"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
)

// trayStrings is the tray menu copy for one language (the tray lives in Go,
// outside the React i18n).
type trayStrings struct {
	connect, disconnect, dpi, open, quit, update string // update: "%s" is the tag
	install                                      string // "%s" is the tag; builds that update themselves
	proxyOn, proxyOff                            string
	fakeSNIOn                                    string
	checkUpdate, upToDate, checkFailed           string
	disconnectQ                                  string // "%d" is the LAN device count
	status                                       map[app.Status]string
}

var trayLangs = map[string]trayStrings{
	"vi": {
		connect: "Kết nối", disconnect: "Ngắt kết nối", dpi: "Vượt DPI", open: "Mở Ghostline", quit: "Thoát",
		update: "Có bản mới %s ↗", install: "Cập nhật lên %s…", proxyOn: "Proxy: bật", proxyOff: "Proxy: tắt", fakeSNIOn: "Fake SNI: bật",
		checkUpdate: "Kiểm tra cập nhật", upToDate: "Đã là bản mới nhất", checkFailed: "Không kiểm tra được cập nhật",
		disconnectQ: "%d thiết bị trong mạng đang dùng DNS của máy này và sẽ mất mạng. Vẫn ngắt kết nối?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Chưa bảo vệ", app.StatusConnecting: "Đang kết nối", app.StatusProtected: "Đã bảo vệ",
			app.StatusDegraded: "Suy giảm", app.StatusDisconnecting: "Đang ngắt", app.StatusError: "Lỗi",
		},
	},
	"en": {
		connect: "Connect", disconnect: "Disconnect", dpi: "DPI bypass", open: "Open Ghostline", quit: "Quit",
		update: "New version %s ↗", install: "Update to %s…", proxyOn: "Proxy: on", proxyOff: "Proxy: off", fakeSNIOn: "Fake SNI: on",
		checkUpdate: "Check for updates", upToDate: "Up to date", checkFailed: "Could not check for updates",
		disconnectQ: "Devices on your network using this PC's DNS: %d. They will lose the internet. Disconnect anyway?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Unprotected", app.StatusConnecting: "Connecting", app.StatusProtected: "Protected",
			app.StatusDegraded: "Degraded", app.StatusDisconnecting: "Disconnecting", app.StatusError: "Error",
		},
	},
	"zh": {
		connect: "连接", disconnect: "断开连接", dpi: "绕过 DPI", open: "打开 Ghostline", quit: "退出",
		update: "新版本 %s ↗", install: "更新至 %s…", proxyOn: "代理：开启", proxyOff: "代理：关闭", fakeSNIOn: "Fake SNI：开启",
		checkUpdate: "检查更新", upToDate: "已是最新版本", checkFailed: "无法检查更新",
		disconnectQ: "局域网中有 %d 台设备正在使用本机 DNS，断开后它们将断网。仍要断开连接吗？",
		status: map[app.Status]string{
			app.StatusDisconnected: "未受保护", app.StatusConnecting: "正在连接", app.StatusProtected: "已受保护",
			app.StatusDegraded: "性能下降", app.StatusDisconnecting: "正在断开", app.StatusError: "错误",
		},
	},
	"ru": {
		connect: "Подключить", disconnect: "Отключить", dpi: "Обход DPI", open: "Открыть Ghostline", quit: "Выход",
		update: "Новая версия %s ↗", install: "Обновить до %s…", proxyOn: "Прокси: вкл.", proxyOff: "Прокси: выкл.", fakeSNIOn: "Fake SNI: вкл.",
		checkUpdate: "Проверить обновления", upToDate: "Установлена последняя версия", checkFailed: "Не удалось проверить обновления",
		disconnectQ: "Устройств в сети, использующих DNS этого ПК: %d. Они потеряют доступ в интернет. Всё равно отключить?",
		status: map[app.Status]string{
			app.StatusDisconnected: "Не защищено", app.StatusConnecting: "Подключение", app.StatusProtected: "Защищено",
			app.StatusDegraded: "Снижено", app.StatusDisconnecting: "Отключение", app.StatusError: "Ошибка",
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
