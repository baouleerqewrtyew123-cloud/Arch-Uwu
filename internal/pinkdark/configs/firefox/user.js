// Pink/purple Firefox setup matching the desktop theme.

// Enable userChrome.css / userContent.css
user_pref("toolkit.legacyUserProfileCustomizations.stylesheets", true);

// Dark theme everywhere
user_pref("ui.systemUsesDarkTheme", 1);
user_pref("layout.css.prefers-color-scheme.content-override", 0);
user_pref("browser.theme.toolbar-theme", 0);
user_pref("browser.theme.content-theme", 0);
user_pref("devtools.theme", "dark");

// Compact, tidy UI
user_pref("browser.uidensity", 1);
user_pref("browser.tabs.tabMinWidth", 76);
user_pref("browser.tabs.closeWindowWithLastTab", false);
user_pref("browser.search.openintab", true);
user_pref("browser.urlbar.openintab", true);

// Smooth scrolling
user_pref("general.smoothScroll", true);
user_pref("general.smoothScroll.msdPhysics.enabled", true);
user_pref("general.smoothScroll.mouseWheel.durationMinMS", 80);

// Cleaner new tab page (no sponsored blocks / stories)
user_pref("browser.newtabpage.activity-stream.showSponsored", false);
user_pref("browser.newtabpage.activity-stream.showSponsoredTopSites", false);
user_pref("browser.newtabpage.activity-stream.feeds.section.topstories", false);
user_pref("browser.newtabpage.activity-stream.feeds.section.topstories.options", "{\"hidden\":true}");

// Less noise
user_pref("browser.aboutConfig.showWarning", false);
user_pref("browser.fullscreen.autohide", true);
user_pref("toolkit.cosmeticAnimations.enabled", true);

// Reliable browsing with VPN (Quattro provides DNS and blocks IPv6/QUIC)
user_pref("network.trr.mode", 5);
user_pref("doh-rollout.mode", 0);
user_pref("network.http.http3.enable", false);
user_pref("network.dns.disableIPv6", true);
