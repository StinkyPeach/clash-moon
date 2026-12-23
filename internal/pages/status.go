package pages

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

// Keep errors from Mihomo and the OS intact. Only recognize complete messages
// from the application, including joined errors and a profile name prefix.
func statusMessage(s string) string {
	c := ui.Current()
	locale := c.Locale()
	if locale == "" || locale == "zh-Hans" || s == "" {
		return s
	}
	tr := locales.In(locale)
	if msg := statusLabels[s]; msg != nil {
		return msg(tr)
	}
	if label := widgets.OptionLabel(locale, s); label != s {
		return label
	}
	if strings.Contains(s, "\n") {
		lines := strings.Split(s, "\n")
		for i, line := range lines {
			lines[i] = statusMessage(line)
		}
		return strings.Join(lines, "\n")
	}
	if reason, ok := strings.CutPrefix(s, "无法以管理员身份重启。"); ok {
		return widgets.OptionLabel(locale, "无法以管理员身份重启。") + statusMessage(reason)
	}
	if i := strings.LastIndex(s, " · "); i >= 0 {
		return s[:i+len(" · ")] + statusMessage(s[i+len(" · "):])
	}
	if field, rest, ok := strings.Cut(s, "需为 "); ok {
		var lo, hi int
		if n, err := fmt.Sscanf(rest, "%d 到 %d 的整数", &lo, &hi); n == 2 && err == nil {
			return tr.MustBeAnIntegerBetweenAnd(widgets.OptionLabel(locale, field), lo, hi)
		}
	}
	for _, mode := range []string{"规则", "直连", "全局"} {
		if s == "内核未切换到"+mode+"模式" {
			return tr.CoreDidNotSwitchToMode(widgets.OptionLabel(locale, mode))
		}
		if rest, ok := strings.CutPrefix(s, "已切换到"+mode+"模式，但无法获取旧连接："); ok {
			return tr.SwitchedToModeButCouldNotListExistingConnections(widgets.OptionLabel(locale, mode), rest)
		}
		if rest, ok := strings.CutPrefix(s, "已切换到"+mode+"模式，但部分旧连接未能断开："); ok {
			return tr.SwitchedToModeButSomeConnectionsCouldNotBeClosed(widgets.OptionLabel(locale, mode), rest)
		}
	}
	if code, ok := strings.CutPrefix(s, "下载订阅失败，HTTP "); ok {
		if n, err := strconv.Atoi(code); err == nil {
			return tr.ProfileDownloadFailedHttp(n)
		}
	}
	for _, pattern := range []struct {
		prefix, suffix string
		format         func(string) string
	}{
		{"无法解密旧版订阅 ", "，已保留原文件", tr.CannotDecryptOldProfileTheOriginalFileWasKept},
		{"打开 Clash Moon 本地数据失败 ", "", tr.CannotOpenLocalClashMoonData},
		{"无法恢复订阅文件 ", "", tr.CannotRestoreProfileFile},
		{"恢复系统代理失败 ", "", tr.FailedToRestoreSystemProxy},
		{"端口 ", " 启动失败", tr.FailedToStartPort},
		{"订阅文件 ", " 缺失或为空，请恢复文件或重新更新订阅", tr.MissingProfileFile},
		{"端口 ", " 不可用，请修改端口后重试", tr.PortIsUnavailableChangeThePortAndTryAgain},
		{"请改用内联或远程集合 ", "", tr.UseAnInlineOrRemoteProviderFor},
		{"工作区缺少 ", " 设置，已保留原文件", tr.WorkspaceIsMissingSettingsTheOriginalFileWasKept},
	} {
		if rest, ok := strings.CutPrefix(s, pattern.prefix); ok {
			if arg, ok := strings.CutSuffix(rest, pattern.suffix); ok {
				return pattern.format(arg)
			}
		}
	}
	return s
}

var statusLabels = map[string]func(locales.Messages) string{
	"无法读写 macOS 系统代理，请检查网络服务和授权":         locales.Messages.MacProxySession,
	"无法创建 macOS 虚拟网卡，请检查授权和网卡名称":         locales.Messages.MacTunSession,
	"无法读写 GNOME 系统代理，请检查桌面会话和 GSettings": locales.Messages.LinuxProxySession,
	"虚拟网卡 DNS 接管失败，请检查 systemd-resolved": locales.Messages.LinuxTunDns,
	"无法访问 /dev/net/tun，请检查 TUN 设备":       locales.Messages.LinuxTunDevice,
	"虚拟网卡授权失败，请检查 Polkit 和 setpriv":      locales.Messages.LinuxTunAuthorization,
	"无法验证随包 Mihomo 内核，请重新安装后再开启虚拟网卡":     locales.Messages.LinuxTunCore,
	" 已启动":                  locales.Messages.StartedSuffix,
	" 延迟测试超时":               locales.Messages.LatencyTestTimedOut,
	"MTU 请填写 1 到 65535 的整数": locales.Messages.EnterAnMtuFrom1To65535,
	"Mihomo 校验失败，请检查订阅配置，原有配置已保留": locales.Messages.MihomoValidationFailed,
	"[已隐藏]": locales.Messages.Hidden,
	"下载失败，请检查网络和订阅地址":            locales.Messages.DownloadFailedCheckTheNetworkAndProfileUrl,
	"保存测速记录失败":                   locales.Messages.CannotSaveLatencyResults,
	"内核启动失败，请查看实时日志":             locales.Messages.CoreFailedToStartCheckLiveLogs,
	"内核尚未启动":                     locales.Messages.CoreHasNotStarted,
	"内核已重启":                      locales.Messages.CoreRestarted,
	"内核意外退出":                     locales.Messages.CoreExitedUnexpectedly,
	"内核未响应，请检查配置后重试":             locales.Messages.CoreDidNotRespondCheckTheConfigurationAndTryAgain,
	"内核未响应，请重试":                  locales.Messages.CoreDidNotRespondTryAgain,
	"内核未就绪":                      locales.Messages.CoreUnavailable,
	"内核未就绪，请重启内核":                locales.Messages.CoreNotReadyRestartTheCore,
	"内核未运行，请在内核设置中重试":            locales.Messages.CoreIsOfflineRetryInCoreSettings,
	"原窗口的应用路径不匹配":                locales.Messages.TheApplicationPathsDoNotMatch,
	"启用的端口不能重复":                  locales.Messages.EnabledPortsMustBeUnique,
	"图标无法读取":                     locales.Messages.CannotReadIcon,
	"工作区状态损坏，已保留原文件":             locales.Messages.WorkspaceDataIsCorruptTheOriginalFileWasKept,
	"工作区由其他版本创建，无法读取":            locales.Messages.CannotReadAWorkspaceCreatedByADifferentVersion,
	"已保存端口":                      locales.Messages.PortSaved,
	"已切换节点":                      locales.Messages.NodeSwitched,
	"已切换订阅":                      locales.Messages.ProfileSwitched,
	"已删除订阅":                      locales.Messages.RemovedProfile,
	"已取消管理员授权，虚拟网卡未开启":           locales.Messages.AdministratorApprovalCanceledTunIsOff,
	"已复制代理环境变量":                  locales.Messages.ProxyEnvironmentVariablesCopied,
	"已是最新版本":                     locales.Messages.YouReUpToDate,
	"已替换被占用的端口":                  locales.Messages.BusyPortsReplaced,
	"已添加规则":                      locales.Messages.RuleAdded,
	"已清空":                        locales.Messages.HistoryCleared,
	"已重置":                        locales.Messages.AppReset,
	"应用已退出":                      locales.Messages.AppHasExited,
	"开启虚拟网卡需要管理员权限":              locales.Messages.TunRequiresAdministratorAccess,
	"当前平台不支持 Windows 管理员重启":      locales.Messages.AdminRestartUnsupported,
	"当前订阅缺少本地配置":                 locales.Messages.TheActiveProfileHasNoLocalConfiguration,
	"新进程未就绪，请使用同一 Windows 账户授权。": locales.Messages.AdminProcessNotReady,
	"无效的代理模式":                    locales.Messages.InvalidProxyMode,
	"无法以管理员身份重启。":                locales.Messages.CouldNotRestartAsAdministrator,
	"日志已清空":                      locales.Messages.LogsCleared,
	"未找到 Mihomo 节点、代理组或规则":       locales.Messages.NoMihomoNodesGroupsOrRulesFound,
	"未找到 Mihomo，请检查随包内核":         locales.Messages.MihomoNotFoundCheckTheBundledCore,
	"正在更新":                       locales.Messages.Updating,
	"正在退出":                       locales.Messages.Quitting,
	"此 Mihomo 版本不支持 Mips 堆栈，请选择 Mixed、gVisor 或 System": locales.Messages.UnsupportedMipsStack,
	"此代理组由内核自动选择":                                      locales.Messages.TheCoreSelectsThisGroupAutomatically,
	"此构建尚未配置签名更新源":                                     locales.Messages.ThisBuildHasNoSignedUpdateSource,
	"此系统集成功能仅支持 Windows":                               locales.Messages.ThisSystemIntegrationRequiresWindows,
	"此订阅地址已存在":                                         locales.Messages.ThisProfileUrlAlreadyExists,
	"此项已存在":                                            locales.Messages.AlreadyExists,
	"流量统计保存失败":                                         locales.Messages.CannotSaveTrafficStatistics,
	"测速完成":                                             locales.Messages.LatencyTestComplete,
	"空数据文件":                                            locales.Messages.EmptyDataFile,
	"端口状态已变化，请重试":                                      locales.Messages.PortStatusChangedTryAgain,
	"端口范围为 1–65535":                                    locales.Messages.PortsMustBeBetween1And65535,
	"等待原窗口退出超时":                                        locales.Messages.TimedOutWaitingForTheOriginalProcessToExit,
	"系统代理需要启用混合端口":                                     locales.Messages.TheSystemProxyRequiresTheMixedPort,
	"绕过地址无效或重复":                                        locales.Messages.InvalidOrDuplicateBypassAddress,
	"节点已超时，请重新测速":                                      locales.Messages.ThisNodeTimedOutTestItAgain,
	"虚拟网卡状态与设置不一致，请检查权限":                               locales.Messages.TunStateDiffersFromSettingsCheckPermissions,
	"虚拟网卡重启请求已失效":                                      locales.Messages.TunRestartRequestExpired,
	"订阅不可读取或超过 16 MB":                                  locales.Messages.TheProfileIsUnreadableOrExceeds16Mb,
	"订阅不存在":                                            locales.Messages.ProfileNotFound,
	"订阅历史写入失败":                                         locales.Messages.FailedToSaveProfileHistory,
	"订阅地址无效":                                           locales.Messages.InvalidProfileUrl,
	"订阅已保存":                                            locales.Messages.ProfileSaved,
	"订阅已删除":                                            locales.Messages.ProfileDeleted,
	"订阅已变更，已忽略过期结果":                                    locales.Messages.ProfileChangedIgnoredTheOutdatedResult,
	"订阅已导入":                                            locales.Messages.ProfileImported,
	"订阅已更新":                                            locales.Messages.ProfileUpdated,
	"订阅待解析，请先更新":                                       locales.Messages.UpdateThisProfileBeforeUsingIt,
	"订阅标识无效":                                           locales.Messages.InvalidProfileId,
	"订阅标识无效或重复":                                        locales.Messages.InvalidOrDuplicateProfileId,
	"设置已保存":                                            locales.Messages.SettingsSaved,
	"请一次导入一个 YAML 文件":                                  locales.Messages.ImportOneYamlFileAtATime,
	"请使用不含账号密码的 HTTP 或 HTTPS 地址":                       locales.Messages.InvalidUrlCredentials,
	"请使用尺寸不超过 2048 的 PNG 或 JPEG 图片":                    locales.Messages.ChooseAPngOrJpegNoLargerThan20482048,
	"请先启用混合端口":                                         locales.Messages.EnableTheMixedPortFirst,
	"请先导入订阅":                                           locales.Messages.ImportAProfileFirst,
	"请先编辑订阅地址":                                         locales.Messages.EditTheProfileUrlFirst,
	"请先选择订阅":                                           locales.Messages.SelectAProfileFirst,
	"请同时填写用户名和密码":                                      locales.Messages.EnterBothUsernameAndPassword,
	"请填写两位国家代码":                                        locales.Messages.EnterATwoLetterCountryCode,
	"请填写地址和端口，例如 any:53":                               locales.Messages.EnterAnAddressAndPortEGAny53,
	"请同时填写域名和地址":                                       locales.Messages.EnterADomainAddressPair,
	"请填写有效的 IP 网段和前缀长度":                                locales.Messages.EnterAValidSubnetAndPrefixLength,
	"请填写有效的保留天数":                                       locales.Messages.EnterAValidRetentionPeriod,
	"请填写有效的响应范围":                                       locales.Messages.EnterAValidResponseRange,
	"请填写有效的文件上限":                                       locales.Messages.EnterAValidFileSizeLimit,
	"请填写有效的网卡名称":                                       locales.Messages.EnterAValidInterfaceName,
	"请填写有效端口或端口范围":                                     locales.Messages.EnterAValidPortOrPortRange,
	"请检查网段及前缀长度":                                       locales.Messages.CheckTheSubnetAndPrefixLength,
	"请检查规则内容":                                          locales.Messages.CheckTheRuleContents,
	"请检查解析服务器地址":                                       locales.Messages.CheckTheResolverAddress,
	"请等待当前操作完成":                                        locales.Messages.WaitForTheCurrentOperationToFinish,
	"请输入 1–40 字的订阅名称":                                  locales.Messages.EnterAProfileNameOf140Characters,
	"请输入不含账号密码的 HTTP 或 HTTPS 地址":                       locales.Messages.EnterUrlWithoutCredentials,
	"请输入有效的 IPv4 CIDR":                                 locales.Messages.EnterAValidIpv4Cidr,
	"请输入有效的代理主机":                                       locales.Messages.EnterAValidProxyHost,
	"请输入有效的监听地址":                                       locales.Messages.EnterAValidListenAddress,
	"请选择 .yaml 或 .yml 文件":                              locales.Messages.ChooseAYamlOrYmlFile,
	"读取测速记录失败":                                         locales.Messages.CannotReadLatencyResults,
	"超过 YAML 别名解析上限":                                   locales.Messages.YamlAliasLimitExceeded,
	"连接已关闭":                                            locales.Messages.ConnectionClosed,
	"配置内容为空":                                           locales.Messages.EmptyConfiguration,
	"重定向无效":                                            locales.Messages.InvalidRedirect,
	"需要网络管理权限":                                         locales.Messages.NetworkAdministrationPrivilegesRequired,
}
