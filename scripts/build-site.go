package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	siteBaseURL = "https://ppc.at"
	releaseDate = "2026-12-23"
	cspPolicy   = "default-src 'self'; base-uri 'self'; object-src 'none'; form-action 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.bunny.net; font-src 'self' https://fonts.bunny.net data:; img-src 'self' data:; connect-src 'self' https://fonts.bunny.net; worker-src 'self' blob:; manifest-src 'self'; upgrade-insecure-requests"
)

// 22 EU official Latin-script languages (EU-24 without Greek 'el' and Bulgarian 'bg').
var supportedLangs = []string{
	"cs", "da", "de", "en", "es", "et", "fi", "fr", "ga", "hr", "hu",
	"it", "lt", "lv", "mt", "nl", "pl", "pt", "ro", "sk", "sl", "sv",
}

var indexablePages = []struct {
	File       string
	Suffix     string
	ChangeFreq string
	Priority   string
}{
	{"index.html", "", "monthly", "1.0"},
	{"security.html", "security.html", "monthly", "0.9"},
	{"administration.html", "administration.html", "monthly", "0.9"},
	{"referenzen.html", "referenzen.html", "monthly", "0.8"},
	{"partner.html", "partner.html", "monthly", "0.7"},
	{"kontakt.html", "kontakt.html", "monthly", "0.9"},
	{"impressum.html", "impressum.html", "yearly", "0.4"},
}

type TitleText struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type Locale struct {
	Code        string `json:"code"`
	OGLocale    string `json:"og_locale"`
	NativeName  string `json:"native_name"`
	EnglishName string `json:"english_name"`
	Common      struct {
		SkipToContent     string `json:"skip_to_content"`
		NavAria           string `json:"nav_aria"`
		LogoAria          string `json:"logo_aria"`
		NavHome           string `json:"nav_home"`
		NavSecurity       string `json:"nav_security"`
		NavAdministration string `json:"nav_administration"`
		NavReferences     string `json:"nav_references"`
		NavPartner        string `json:"nav_partner"`
		NavContact        string `json:"nav_contact"`
		CallNowTitle      string `json:"call_now_title"`
		CallAriaPrefix    string `json:"call_aria_prefix"`
		ThemeDarkAria     string `json:"theme_dark_aria"`
		ThemeLightAria    string `json:"theme_light_aria"`
		MenuOpenAria      string `json:"menu_open_aria"`
		MenuCloseAria     string `json:"menu_close_aria"`
		LangSwitcherAria  string `json:"lang_switcher_aria"`
		BreadcrumbAria    string `json:"breadcrumb_aria"`
		FooterTaglineS    string `json:"footer_tagline_short"`
		FooterTaglineL    string `json:"footer_tagline_long"`
		FooterPages       string `json:"footer_pages"`
		FooterLegal       string `json:"footer_legal"`
		FooterImprint     string `json:"footer_imprint"`
		FooterPrivacy     string `json:"footer_privacy"`
		JSONLDDesc        string `json:"jsonld_description"`
		AreaServed        string `json:"area_served"`
	} `json:"common"`
	Home struct {
		TitleClassic    string      `json:"title_classic"`
		TitleWarm       string      `json:"title_warm"`
		MetaDesc        string      `json:"meta_desc"`
		Eyebrow         string      `json:"eyebrow"`
		HeroH1Before    string      `json:"hero_h1_before"`
		HeroH1Accent    string      `json:"hero_h1_accent"`
		HeroH1After     string      `json:"hero_h1_after"`
		HeroLead        string      `json:"hero_lead"`
		BtnCall         string      `json:"btn_call"`
		BtnCallback     string      `json:"btn_callback"`
		BtnServices     string      `json:"btn_services"`
		TrustYears      string      `json:"trust_years"`
		TrustContact    string      `json:"trust_contact"`
		TrustCosts      string      `json:"trust_costs"`
		PenguinAlt      string      `json:"penguin_alt"`
		Float1Title     string      `json:"float1_title"`
		Float1Sub       string      `json:"float1_sub"`
		Float2Title     string      `json:"float2_title"`
		Float2Sub       string      `json:"float2_sub"`
		ServicesKicker  string      `json:"services_kicker"`
		ServicesH2      string      `json:"services_h2"`
		ServicesLead    string      `json:"services_lead"`
		ServiceSecTitle string      `json:"service_sec_title"`
		ServiceSecText  string      `json:"service_sec_text"`
		ServiceAdmTitle string      `json:"service_admin_title"`
		ServiceAdmText  string      `json:"service_admin_text"`
		LearnMore       string      `json:"learn_more"`
		CompareKicker   string      `json:"compare_kicker"`
		CompareH2       string      `json:"compare_h2"`
		CompareLead     string      `json:"compare_lead"`
		CompareBadTitle string      `json:"compare_bad_title"`
		CompareBadItems []string    `json:"compare_bad_items"`
		CompareGoodTitl string      `json:"compare_good_title"`
		CompareGoodItms []string    `json:"compare_good_items"`
		StepsKicker     string      `json:"steps_kicker"`
		StepsH2         string      `json:"steps_h2"`
		StepsLead       string      `json:"steps_lead"`
		Steps           []TitleText `json:"steps"`
		CTAH2           string      `json:"cta_h2"`
		CTAText         string      `json:"cta_text"`
		CTAContactBtn   string      `json:"cta_contact_btn"`
	} `json:"home"`
	Security struct {
		Title          string      `json:"title"`
		MetaDesc       string      `json:"meta_desc"`
		Kicker         string      `json:"kicker"`
		H1             string      `json:"h1"`
		Lead           string      `json:"lead"`
		IlluAlt        string      `json:"illu_alt"`
		Quote          string      `json:"quote"`
		StoryP1        string      `json:"story_p1"`
		StoryP2        string      `json:"story_p2"`
		StoryStrong    string      `json:"story_strong"`
		ServicesKicker string      `json:"services_kicker"`
		ServicesH2     string      `json:"services_h2"`
		Cards          []TitleText `json:"cards"`
		CTAH2          string      `json:"cta_h2"`
		CTAText        string      `json:"cta_text"`
		CTACall        string      `json:"cta_call"`
		CTAContact     string      `json:"cta_contact"`
	} `json:"security"`
	Administration struct {
		Title          string      `json:"title"`
		MetaDesc       string      `json:"meta_desc"`
		Kicker         string      `json:"kicker"`
		H1             string      `json:"h1"`
		Lead           string      `json:"lead"`
		IlluAlt        string      `json:"illu_alt"`
		Quote          string      `json:"quote"`
		StoryP1        string      `json:"story_p1"`
		StoryStrong    string      `json:"story_strong"`
		ServicesKicker string      `json:"services_kicker"`
		ServicesH2     string      `json:"services_h2"`
		Cards          []TitleText `json:"cards"`
		Benefits       []TitleText `json:"benefits"`
		Note           string      `json:"note"`
		CTAH2          string      `json:"cta_h2"`
		CTAText        string      `json:"cta_text"`
		CTACall        string      `json:"cta_call"`
		CTAContact     string      `json:"cta_contact"`
	} `json:"administration"`
	References struct {
		Title      string `json:"title"`
		MetaDesc   string `json:"meta_desc"`
		Kicker     string `json:"kicker"`
		H1         string `json:"h1"`
		Lead       string `json:"lead"`
		IlluAlt    string `json:"illu_alt"`
		Note       string `json:"note"`
		CTAH2      string `json:"cta_h2"`
		CTAText    string `json:"cta_text"`
		CTAContact string `json:"cta_contact"`
	} `json:"references"`
	Partner struct {
		Title        string `json:"title"`
		MetaDesc     string `json:"meta_desc"`
		Kicker       string `json:"kicker"`
		H1           string `json:"h1"`
		Lead         string `json:"lead"`
		IlluAlt      string `json:"illu_alt"`
		MalamaKicker string `json:"malama_kicker"`
		MalamaText   string `json:"malama_text"`
		MalamaCTA    string `json:"malama_cta"`
		CTAH2        string `json:"cta_h2"`
		CTAText      string `json:"cta_text"`
		CTACall      string `json:"cta_call"`
		CTAContact   string `json:"cta_contact"`
	} `json:"partner"`
	Contact struct {
		Title               string            `json:"title"`
		MetaDesc            string            `json:"meta_desc"`
		Kicker              string            `json:"kicker"`
		H1Classic           string            `json:"h1_classic"`
		H1Warm              string            `json:"h1_warm"`
		Lead                string            `json:"lead"`
		IlluAlt             string            `json:"illu_alt"`
		FormH2              string            `json:"form_h2"`
		FormIntro           string            `json:"form_intro"`
		LabelName           string            `json:"label_name"`
		LabelEmail          string            `json:"label_email"`
		LabelPhone          string            `json:"label_phone"`
		LabelTopic          string            `json:"label_topic"`
		TopicCallback       string            `json:"topic_callback"`
		TopicSecurity       string            `json:"topic_security"`
		TopicAdministration string            `json:"topic_administration"`
		TopicOther          string            `json:"topic_other"`
		LabelMessage        string            `json:"label_message"`
		PrivacyBeforeLink   string            `json:"privacy_before_link"`
		PrivacyLinkText     string            `json:"privacy_link_text"`
		PrivacyAfterLink    string            `json:"privacy_after_link"`
		AltchaLabel         string            `json:"altcha_label"`
		AltchaVerifying     string            `json:"altcha_verifying"`
		AltchaVerified      string            `json:"altcha_verified"`
		AltchaError         string            `json:"altcha_error"`
		SubmitBtn           string            `json:"submit_btn"`
		PrivacyNote         string            `json:"privacy_note"`
		AsideAria           string            `json:"aside_aria"`
		CardPhone           string            `json:"card_phone"`
		CardEmail           string            `json:"card_email"`
		CardLocation        string            `json:"card_location"`
		CardPerson          string            `json:"card_person"`
		JS                  map[string]string `json:"js"`
	} `json:"contact"`
	Imprint struct {
		Title          string   `json:"title"`
		MetaDesc       string   `json:"meta_desc"`
		Kicker         string   `json:"kicker"`
		H1             string   `json:"h1"`
		ImprintH2      string   `json:"imprint_h2"`
		OwnerLabel     string   `json:"owner_label"`
		Country        string   `json:"country"`
		PhoneLabel     string   `json:"phone_label"`
		EmailLabel     string   `json:"email_label"`
		WebsiteLabel   string   `json:"website_label"`
		VatLine        string   `json:"vat_line"`
		BusinessLine   string   `json:"business_line"`
		ChamberLine    string   `json:"chamber_line"`
		AuthorityLine  string   `json:"authority_line"`
		LawPrefix      string   `json:"law_prefix"`
		LawSuffix      string   `json:"law_suffix"`
		ODRBefore      string   `json:"odr_before"`
		ODRAfter       string   `json:"odr_after"`
		PrivacyH2      string   `json:"privacy_h2"`
		ControllerIntr string   `json:"controller_intro"`
		ContactDataP   string   `json:"contact_data_p"`
		FormH3         string   `json:"form_h3"`
		FormP          string   `json:"form_p"`
		PurposeH3      string   `json:"purpose_h3"`
		PurposeItems   []string `json:"purpose_items"`
		HostingH3      string   `json:"hosting_h3"`
		HostingP       string   `json:"hosting_p"`
		FontsH3        string   `json:"fonts_h3"`
		FontsP         string   `json:"fonts_p"`
		CookiesH3      string   `json:"cookies_h3"`
		CookiesPBefore string   `json:"cookies_p_before"`
		CookiesPAfter  string   `json:"cookies_p_after"`
		RetentionH3    string   `json:"retention_h3"`
		RetentionP     string   `json:"retention_p"`
		RightsH3       string   `json:"rights_h3"`
		RightsItems    []string `json:"rights_items"`
		RightsDSBBef   string   `json:"rights_dsb_before"`
		RightsDSBAft   string   `json:"rights_dsb_after"`
		PrivacyClosing string   `json:"privacy_closing"`
	} `json:"imprint"`
	NotFound struct {
		Title     string `json:"title"`
		MetaDesc  string `json:"meta_desc"`
		Kicker    string `json:"kicker"`
		H1Classic string `json:"h1_classic"`
		H1Warm    string `json:"h1_warm"`
		Text      string `json:"text"`
		BtnHome   string `json:"btn_home"`
		BtnCall   string `json:"btn_call"`
	} `json:"notfound"`
}

type Theme struct {
	Dir             string
	Warm            bool
	ThemeColorLight string
	ThemeColorDark  string
	FontHref        string
}

var themes = []Theme{
	{
		Dir:             "theweb",
		Warm:            false,
		ThemeColorLight: "#f0b429",
		ThemeColorDark:  "#0d1b2a",
		FontHref:        "https://fonts.bunny.net/css?family=nunito:400,600,700,800&display=swap",
	},
	{
		Dir:             "theweb2",
		Warm:            true,
		ThemeColorLight: "#fbf6ef",
		ThemeColorDark:  "#1c1612",
		FontHref:        "https://fonts.bunny.net/css?family=fraunces:400i,500,600,600i|figtree:400,500,600,700&display=swap",
	},
}

var refClients = []struct {
	Mono string
	Name string
}{
	{"SK", "Stadterneuerungsfonds Korneuburg"},
	{"AG", "Anna-Gold Handels GesmbH"},
	{"NF", "Naturfreunde Österreich"},
	{"RI", "Rath Industriebedarf"},
	{"EG", "Elektro Gönner KG"},
	{"IM", "Iron Mountain biss GmbH"},
}

var securityIcons = []string{
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="M9.5 12.5 11 14l3.5-3.5"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2" y="7" width="20" height="14" rx="2"/><path d="M16 7V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v2"/><circle cx="12" cy="14" r="2"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a15 15 0 0 1 0 18M12 3a15 15 0 0 0 0 18"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.55a8 8 0 0 1 14 0"/><path d="M8.5 15.5a4.5 4.5 0 0 1 7 0"/><circle cx="12" cy="19" r="1"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3v18M5 8l7-5 7 5M5 16l7 5 7-5"/></svg>`,
}

var adminIcons = []string{
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 12h-4l-3 9L9 3l-3 9H2"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M23 4v6h-6M1 20v-6h6"/><path d="M3.5 9a9 9 0 0 1 14.1-3.4L23 10M1 14l5.4 4.4A9 9 0 0 0 20.5 15"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v6c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 11v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.55a8 8 0 0 1 14 0"/><path d="M8.5 15.5a4.5 4.5 0 0 1 7 0"/><circle cx="12" cy="19" r="1"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>`,
	`<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/></svg>`,
}

const (
	svgPhoneSm = `<svg class="icon icon-sm" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72c.13.81.36 1.6.68 2.35a2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45c.75.32 1.54.55 2.35.68A2 2 0 0 1 22 16.92z"/></svg>`
	svgPhone   = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72c.13.81.36 1.6.68 2.35a2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45c.75.32 1.54.55 2.35.68A2 2 0 0 1 22 16.92z"/></svg>`
	svgMail    = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 6-10 7L2 6"/></svg>`
	svgPin     = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0Z"/><circle cx="12" cy="10" r="3"/></svg>`
	svgUser    = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="8" r="4"/><path d="M4 21v-1a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v1"/></svg>`
	svgArrowSm = `<svg class="icon icon-sm" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>`
	svgSun     = `<svg class="icon icon-sm icon-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>`
	svgMoon    = `<svg class="icon icon-sm icon-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 14.5A8.5 8.5 0 1 1 9.5 3a7 7 0 0 0 11.5 11.5z"/></svg>`
	svgMenu    = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 6h16M4 12h16M4 18h16"/></svg>`
	svgGlobe   = `<svg class="icon icon-sm" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="M2 12h20M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/></svg>`
	svgChevron = `<svg class="chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>`
	svgNo      = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 6 6 18M6 6l12 12"/></svg>`
	svgOk      = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`
	svgCheck2  = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`
	svgShieldC = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="M9.5 12.5 11 14l3.5-3.5"/></svg>`
	svgLeaf    = `<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M11 20A7 7 0 0 1 9.8 6.1C15.5 5 17 4.48 19 2c1 2 2 4.18 2 8 0 5.5-4.78 10-10 10Z"/><path d="M2 21c0-3 1.85-5.36 5.08-6C9.5 14.52 12 13 13 12"/></svg>`
)

func esc(s string) string {
	return html.EscapeString(s)
}

func mustReadVersion(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		panic(fmt.Errorf("read VERSION: %w", err))
	}
	v := strings.TrimSpace(string(b))
	if v == "" {
		panic("VERSION file is empty")
	}
	return v
}

func loadLocales(root string) []*Locale {
	out := make([]*Locale, 0, len(supportedLangs))
	for _, code := range supportedLangs {
		p := filepath.Join(root, "i18n", code+".json")
		raw, err := os.ReadFile(p)
		if err != nil {
			panic(fmt.Errorf("read %s: %w", p, err))
		}
		var loc Locale
		if err := json.Unmarshal(raw, &loc); err != nil {
			panic(fmt.Errorf("parse %s: %w", p, err))
		}
		if err := validateLocale(&loc, code); err != nil {
			panic(fmt.Errorf("validate %s: %w", p, err))
		}
		out = append(out, &loc)
	}
	return out
}

func validateLocale(l *Locale, expectedCode string) error {
	if l.Code != expectedCode {
		return fmt.Errorf("code mismatch: got %q want %q", l.Code, expectedCode)
	}
	reqStrings := map[string]string{
		"og_locale":             l.OGLocale,
		"native_name":           l.NativeName,
		"common.nav_home":       l.Common.NavHome,
		"common.lang_switcher":  l.Common.LangSwitcherAria,
		"home.title_classic":    l.Home.TitleClassic,
		"home.title_warm":       l.Home.TitleWarm,
		"home.hero_h1_accent":   l.Home.HeroH1Accent,
		"security.h1":           l.Security.H1,
		"administration.h1":     l.Administration.H1,
		"references.h1":         l.References.H1,
		"partner.h1":            l.Partner.H1,
		"contact.title":         l.Contact.Title,
		"contact.altcha_label":  l.Contact.AltchaLabel,
		"imprint.privacy_h2":    l.Imprint.PrivacyH2,
		"notfound.title":        l.NotFound.Title,
	}
	for k, v := range reqStrings {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("empty required field %s", k)
		}
	}
	if len(l.Home.CompareBadItems) != 3 || len(l.Home.CompareGoodItms) != 3 || len(l.Home.Steps) != 3 {
		return fmt.Errorf("home lists invalid lengths")
	}
	if len(l.Security.Cards) != 8 {
		return fmt.Errorf("security.cards length %d != 8", len(l.Security.Cards))
	}
	if len(l.Administration.Cards) != 8 || len(l.Administration.Benefits) != 3 {
		return fmt.Errorf("administration cards/benefits invalid lengths")
	}
	if len(l.Imprint.PurposeItems) != 3 || len(l.Imprint.RightsItems) != 3 {
		return fmt.Errorf("imprint lists invalid lengths")
	}
	reqJS := []string{
		"privacy_unchecked", "altcha_incomplete", "sending", "sent_ok",
		"network_error", "send_failed_generic", "err_captcha_failed",
		"err_rate_limited", "err_too_fast", "err_form_expired",
		"err_privacy_required", "err_send_failed", "err_invalid_email",
		"err_invalid_message", "err_invalid_name", "err_forbidden",
		"help_http_prefix", "help_http_suffix", "help_not_json",
		"help_incomplete_json", "help_unreachable",
	}
	for _, k := range reqJS {
		if strings.TrimSpace(l.Contact.JS[k]) == "" {
			return fmt.Errorf("missing contact.js.%s", k)
		}
	}
	return nil
}

func renderHreflangLinks(suffix string, locales []*Locale) string {
	var b strings.Builder
	for _, l := range locales {
		fmt.Fprintf(&b, "  <link rel=\"alternate\" hreflang=\"%s\" href=\"%s/%s/%s\">\n", l.Code, siteBaseURL, l.Code, suffix)
	}
	fmt.Fprintf(&b, "  <link rel=\"alternate\" hreflang=\"x-default\" href=\"%s/de/%s\">\n", siteBaseURL, suffix)
	return b.String()
}

func renderHead(th Theme, loc *Locale, locales []*Locale, version, title, desc, pageFile, canonicalSuffix string, noindex, includeAltcha, includeJSONLD bool) string {
	var b strings.Builder
	pageURL := fmt.Sprintf("%s/%s/%s", siteBaseURL, loc.Code, canonicalSuffix)

	b.WriteString("<!DOCTYPE html>\n")
	fmt.Fprintf(&b, "<html lang=\"%s\">\n", loc.Code)
	b.WriteString("<head>\n")
	b.WriteString("  <meta charset=\"UTF-8\">\n")
	b.WriteString("  <meta name=\"referrer\" content=\"strict-origin-when-cross-origin\">\n")
	fmt.Fprintf(&b, "  <meta http-equiv=\"Content-Security-Policy\" content=\"%s\">\n", cspPolicy)
	b.WriteString("  <meta http-equiv=\"X-Content-Type-Options\" content=\"nosniff\">\n")
	b.WriteString("  <script src=\"../assets/js/theme-init.js\"></script>\n")
	b.WriteString("  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	fmt.Fprintf(&b, "  <meta name=\"version\" content=\"%s\">\n", esc(version))
	fmt.Fprintf(&b, "  <!-- PPCWeb Version %s | %s | lang=%s -->\n", esc(version), releaseDate, loc.Code)
	b.WriteString("  <meta name=\"author\" content=\"Ing. Wolfgang Preier, Penguin Power Communication\">\n")
	fmt.Fprintf(&b, "  <meta name=\"theme-color\" content=\"%s\" media=\"(prefers-color-scheme: light)\">\n", th.ThemeColorLight)
	fmt.Fprintf(&b, "  <meta name=\"theme-color\" content=\"%s\" media=\"(prefers-color-scheme: dark)\">\n", th.ThemeColorDark)
	if noindex {
		b.WriteString("  <meta name=\"robots\" content=\"noindex\">\n")
	}
	fmt.Fprintf(&b, "  <title>%s</title>\n", esc(title))
	fmt.Fprintf(&b, "  <meta name=\"description\" content=\"%s\">\n", esc(desc))
	fmt.Fprintf(&b, "  <link rel=\"canonical\" href=\"%s\">\n", pageURL)
	if !noindex {
		b.WriteString(renderHreflangLinks(canonicalSuffix, locales))
	}
	b.WriteString("  <link rel=\"icon\" href=\"../assets/images/favicon.svg\" type=\"image/svg+xml\">\n")
	b.WriteString("  <link rel=\"manifest\" href=\"../site.webmanifest\">\n")
	b.WriteString("  <link rel=\"author\" type=\"text/plain\" href=\"../humans.txt\">\n")
	b.WriteString("  <meta property=\"og:type\" content=\"website\">\n")
	fmt.Fprintf(&b, "  <meta property=\"og:locale\" content=\"%s\">\n", esc(loc.OGLocale))
	b.WriteString("  <meta property=\"og:site_name\" content=\"Penguin Power Communication\">\n")
	fmt.Fprintf(&b, "  <meta property=\"og:url\" content=\"%s\">\n", pageURL)
	fmt.Fprintf(&b, "  <meta property=\"og:title\" content=\"%s\">\n", esc(title))
	fmt.Fprintf(&b, "  <meta property=\"og:description\" content=\"%s\">\n", esc(desc))
	b.WriteString("  <meta property=\"og:image\" content=\"https://ppc.at/assets/images/penguin.jpg\">\n")
	b.WriteString("  <meta name=\"twitter:card\" content=\"summary_large_image\">\n")
	fmt.Fprintf(&b, "  <meta name=\"twitter:title\" content=\"%s\">\n", esc(title))
	fmt.Fprintf(&b, "  <meta name=\"twitter:description\" content=\"%s\">\n", esc(desc))
	b.WriteString("  <meta name=\"twitter:image\" content=\"https://ppc.at/assets/images/penguin.jpg\">\n")
	b.WriteString("  <link rel=\"preconnect\" href=\"https://fonts.bunny.net\">\n")
	fmt.Fprintf(&b, "  <link href=\"%s\" rel=\"stylesheet\">\n", th.FontHref)
	b.WriteString("  <link rel=\"stylesheet\" href=\"../assets/css/style.css\">\n")
	if includeAltcha {
		b.WriteString("  <script async defer src=\"../assets/js/altcha.min.js\" type=\"module\"></script>\n")
	}
	if includeJSONLD {
		ld := map[string]any{
			"@context":      "https://schema.org",
			"@type":         "ProfessionalService",
			"name":          "Penguin Power Communication",
			"alternateName": "PPC",
			"inLanguage":    loc.Code,
			"url":           pageURL,
			"logo":          siteBaseURL + "/assets/images/logo.jpg",
			"image":         siteBaseURL + "/assets/images/penguin.jpg",
			"description":   loc.Common.JSONLDDesc,
			"telephone":     "+43-664-8585826",
			"email":         "preier@ppc.at",
			"address": map[string]string{
				"@type":           "PostalAddress",
				"streetAddress":   "Sportplatzgasse 3",
				"postalCode":      "7441",
				"addressLocality": "Pilgersdorf",
				"addressCountry":  "AT",
			},
			"areaServed": map[string]string{
				"@type": "AdministrativeArea",
				"name":  loc.Common.AreaServed,
			},
			"founder": map[string]string{
				"@type": "Person",
				"name":  "Ing. Wolfgang Preier",
			},
			"sameAs": []string{"https://malama.at"},
		}
		jb, _ := json.MarshalIndent(ld, "  ", "  ")
		b.WriteString("  <script type=\"application/ld+json\">\n  ")
		b.Write(jb)
		b.WriteString("\n  </script>\n")
	}
	b.WriteString("</head>\n")
	return b.String()
}

func renderHeader(th Theme, loc *Locale, locales []*Locale, activePage string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<body>\n  <a class=\"skip-link\" href=\"#main\">%s</a>\n", esc(loc.Common.SkipToContent))
	b.WriteString("  <header class=\"header\">\n")
	fmt.Fprintf(&b, "    <nav class=\"nav\" aria-label=\"%s\">\n", esc(loc.Common.NavAria))
	if th.Warm {
		fmt.Fprintf(&b, "      <a href=\"index.html\" class=\"logo\" aria-label=\"%s\">\n", esc(loc.Common.LogoAria))
		b.WriteString("        <img src=\"../assets/images/logo-light.png\" alt=\"Penguin Power Communication\" width=\"532\" height=\"282\">\n")
		b.WriteString("      </a>\n")
	} else {
		fmt.Fprintf(&b, "      <a href=\"index.html\" class=\"logo\" aria-label=\"%s\">\n", esc(loc.Common.LogoAria))
		b.WriteString("        <img src=\"../assets/images/logo.jpg\" alt=\"Penguin Power Communication\">\n")
		b.WriteString("      </a>\n")
	}

	navItems := []struct {
		File  string
		Label string
	}{
		{"index.html", loc.Common.NavHome},
		{"security.html", loc.Common.NavSecurity},
		{"administration.html", loc.Common.NavAdministration},
		{"referenzen.html", loc.Common.NavReferences},
		{"partner.html", loc.Common.NavPartner},
		{"kontakt.html", loc.Common.NavContact},
	}

	b.WriteString("      <ul class=\"nav-links\">\n")
	for _, it := range navItems {
		if it.File == activePage {
			fmt.Fprintf(&b, "        <li><a href=\"%s\" class=\"active\" aria-current=\"page\">%s</a></li>\n", it.File, esc(it.Label))
		} else {
			fmt.Fprintf(&b, "        <li><a href=\"%s\">%s</a></li>\n", it.File, esc(it.Label))
		}
	}
	b.WriteString("      </ul>\n")

	b.WriteString("      <div class=\"nav-actions\">\n")
	phoneIcon := svgPhone
	if th.Warm {
		phoneIcon = svgPhoneSm
	}
	fmt.Fprintf(&b, "        <a href=\"tel:+436648585826\" class=\"nav-phone\" title=\"%s\" aria-label=\"%s +43 664 8585826\">\n", esc(loc.Common.CallNowTitle), esc(loc.Common.CallAriaPrefix))
	fmt.Fprintf(&b, "          %s\n", phoneIcon)
	b.WriteString("          <span>+43 664 8585826</span>\n")
	b.WriteString("        </a>\n")

	// Language switcher
	targetSuffix := activePage
	if activePage == "index.html" || activePage == "" {
		targetSuffix = ""
	}
	b.WriteString("        <div class=\"lang-switcher\">\n")
	fmt.Fprintf(&b, "          <button class=\"lang-toggle\" type=\"button\" aria-haspopup=\"true\" aria-expanded=\"false\" aria-label=\"%s\">\n", esc(loc.Common.LangSwitcherAria))
	fmt.Fprintf(&b, "            %s<span>%s</span>%s\n", svgGlobe, strings.ToUpper(loc.Code), svgChevron)
	b.WriteString("          </button>\n")
	fmt.Fprintf(&b, "          <div class=\"lang-menu\" role=\"menu\" aria-label=\"%s\">\n", esc(loc.Common.LangSwitcherAria))
	for _, other := range locales {
		href := "../" + other.Code + "/" + targetSuffix
		activeAttr := ""
		if other.Code == loc.Code {
			activeAttr = ` class="active" aria-current="true"`
		}
		fmt.Fprintf(&b, "            <a href=\"%s\" hreflang=\"%s\" lang=\"%s\" data-lang=\"%s\" role=\"menuitem\"%s><span class=\"lang-code\">%s</span><span>%s</span></a>\n",
			href, other.Code, other.Code, other.Code, activeAttr, strings.ToUpper(other.Code), esc(other.NativeName))
	}
	b.WriteString("          </div>\n")
	b.WriteString("        </div>\n")

	fmt.Fprintf(&b, "        <button class=\"theme-toggle\" id=\"theme-toggle\" type=\"button\" aria-label=\"%s\" data-label-dark=\"%s\" data-label-light=\"%s\">\n",
		esc(loc.Common.ThemeDarkAria), esc(loc.Common.ThemeDarkAria), esc(loc.Common.ThemeLightAria))
	fmt.Fprintf(&b, "          %s\n          %s\n        </button>\n", svgSun, svgMoon)
	fmt.Fprintf(&b, "        <button class=\"menu-toggle\" type=\"button\" aria-label=\"%s\" data-label-open=\"%s\" data-label-close=\"%s\" aria-expanded=\"false\">\n",
		esc(loc.Common.MenuOpenAria), esc(loc.Common.MenuOpenAria), esc(loc.Common.MenuCloseAria))
	fmt.Fprintf(&b, "          %s\n        </button>\n", svgMenu)
	b.WriteString("      </div>\n")
	b.WriteString("    </nav>\n")
	b.WriteString("  </header>\n\n")
	return b.String()
}

func renderFooter(th Theme, loc *Locale, version string, includeContactJS bool) string {
	var b strings.Builder
	b.WriteString("  <footer class=\"footer\">\n    <div class=\"footer-inner\">\n")
	if th.Warm {
		b.WriteString("      <div class=\"footer-brand\">\n")
		b.WriteString("        <h4>Penguin Power Communication</h4>\n")
		fmt.Fprintf(&b, "        <p>%s</p>\n", esc(loc.Common.FooterTaglineL))
		b.WriteString("        <div class=\"footer-contact\">\n")
		fmt.Fprintf(&b, "          <a href=\"tel:+436648585826\">%s+43 664 8585826</a>\n", svgPhone)
		fmt.Fprintf(&b, "          <a href=\"mailto:preier@ppc.at\">%spreier@ppc.at</a>\n", svgMail)
		b.WriteString("        </div>\n      </div>\n")
		b.WriteString("      <div>\n")
		fmt.Fprintf(&b, "        <h4>%s</h4>\n        <ul>\n", esc(loc.Common.FooterPages))
		fmt.Fprintf(&b, "          <li><a href=\"security.html\">%s</a></li>\n", esc(loc.Common.NavSecurity))
		fmt.Fprintf(&b, "          <li><a href=\"administration.html\">%s</a></li>\n", esc(loc.Common.NavAdministration))
		fmt.Fprintf(&b, "          <li><a href=\"referenzen.html\">%s</a></li>\n", esc(loc.Common.NavReferences))
		fmt.Fprintf(&b, "          <li><a href=\"partner.html\">%s</a></li>\n", esc(loc.Common.NavPartner))
		fmt.Fprintf(&b, "          <li><a href=\"kontakt.html\">%s</a></li>\n", esc(loc.Common.NavContact))
		b.WriteString("        </ul>\n      </div>\n      <div>\n")
		fmt.Fprintf(&b, "        <h4>%s</h4>\n        <ul>\n", esc(loc.Common.FooterLegal))
		fmt.Fprintf(&b, "          <li><a href=\"impressum.html\">%s</a></li>\n", esc(loc.Common.FooterImprint))
		fmt.Fprintf(&b, "          <li><a href=\"impressum.html#datenschutz\">%s</a></li>\n", esc(loc.Common.FooterPrivacy))
		b.WriteString("        </ul>\n      </div>\n    </div>\n")
		b.WriteString("    <div class=\"footer-bottom\">\n")
		b.WriteString("      <span>© 2026 Penguin Power Communication · Sportplatzgasse 3, 7441 Pilgersdorf</span>\n")
		fmt.Fprintf(&b, "      <span>ppc.at · v%s</span>\n", esc(version))
		b.WriteString("    </div>\n  </footer>\n")
	} else {
		b.WriteString("      <div>\n")
		b.WriteString("        <h4>Penguin Power Communication</h4>\n")
		fmt.Fprintf(&b, "        <p>Ing. Wolfgang Preier<br>%s</p>\n", esc(loc.Common.FooterTaglineS))
		b.WriteString("        <p><a class=\"footer-phone\" href=\"tel:+436648585826\">+43 664 8585826</a></p>\n")
		b.WriteString("        <p><a class=\"footer-mail\" href=\"mailto:preier@ppc.at\">preier@ppc.at</a></p>\n")
		b.WriteString("      </div>\n      <div>\n")
		fmt.Fprintf(&b, "        <h4>%s</h4>\n        <p>\n", esc(loc.Common.FooterPages))
		fmt.Fprintf(&b, "          <a href=\"security.html\">%s</a><br>\n", esc(loc.Common.NavSecurity))
		fmt.Fprintf(&b, "          <a href=\"administration.html\">%s</a><br>\n", esc(loc.Common.NavAdministration))
		fmt.Fprintf(&b, "          <a href=\"referenzen.html\">%s</a><br>\n", esc(loc.Common.NavReferences))
		fmt.Fprintf(&b, "          <a href=\"partner.html\">%s</a><br>\n", esc(loc.Common.NavPartner))
		fmt.Fprintf(&b, "          <a href=\"kontakt.html\">%s</a>\n", esc(loc.Common.NavContact))
		b.WriteString("        </p>\n      </div>\n      <div>\n")
		fmt.Fprintf(&b, "        <h4>%s</h4>\n        <p>\n", esc(loc.Common.FooterLegal))
		fmt.Fprintf(&b, "          <a href=\"impressum.html\">%s</a><br>\n", esc(loc.Common.FooterImprint))
		fmt.Fprintf(&b, "          <a href=\"impressum.html#datenschutz\">%s</a>\n", esc(loc.Common.FooterPrivacy))
		b.WriteString("        </p>\n      </div>\n    </div>\n")
		b.WriteString("    <div class=\"footer-bottom\">\n")
		b.WriteString("      <span>© 2026 Penguin Power Communication</span>\n")
		fmt.Fprintf(&b, "      <span>ppc.at · v<span id=\"site-version\">%s</span></span>\n", esc(version))
		b.WriteString("    </div>\n  </footer>\n")
	}
	b.WriteString("  <script src=\"../assets/js/main.js\"></script>\n")
	if includeContactJS {
		b.WriteString("  <script src=\"../assets/js/contact.js\"></script>\n")
	}
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

func renderIndex(th Theme, loc *Locale, locales []*Locale, version string) string {
	title := loc.Home.TitleClassic
	if th.Warm {
		title = loc.Home.TitleWarm
	}
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, title, loc.Home.MetaDesc, "index.html", "", false, false, true))
	b.WriteString(renderHeader(th, loc, locales, "index.html"))

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"hero\">\n      <div class=\"container hero-inner\">\n        <div class=\"hero-content\">\n")
		fmt.Fprintf(&b, "          <span class=\"eyebrow\"><span class=\"eyebrow-dot\"></span>%s</span>\n", esc(loc.Home.Eyebrow))
		fmt.Fprintf(&b, "          <h1>%s<em>%s</em>%s</h1>\n", esc(loc.Home.HeroH1Before), esc(loc.Home.HeroH1Accent), esc(loc.Home.HeroH1After))
		fmt.Fprintf(&b, "          <p class=\"lead\">%s</p>\n", esc(loc.Home.HeroLead))
		b.WriteString("          <div class=\"hero-buttons\">\n")
		fmt.Fprintf(&b, "            <a href=\"tel:+436648585826\" class=\"btn btn-primary\">%s%s</a>\n", svgPhoneSm, esc(loc.Home.BtnCall))
		fmt.Fprintf(&b, "            <a href=\"kontakt.html\" class=\"btn btn-outline\">%s</a>\n", esc(loc.Home.BtnCallback))
		b.WriteString("          </div>\n          <div class=\"trust-row\">\n")
		fmt.Fprintf(&b, "            <div class=\"trust-item\"><strong>20+</strong><span>%s</span></div>\n", esc(loc.Home.TrustYears))
		fmt.Fprintf(&b, "            <div class=\"trust-item\"><strong>1</strong><span>%s</span></div>\n", esc(loc.Home.TrustContact))
		fmt.Fprintf(&b, "            <div class=\"trust-item\"><strong>0</strong><span>%s</span></div>\n", esc(loc.Home.TrustCosts))
		b.WriteString("          </div>\n        </div>\n        <div class=\"hero-visual\">\n          <div class=\"hero-arch\">\n")
		fmt.Fprintf(&b, "            <img src=\"../assets/images/penguin-warm.webp\" alt=\"%s\" width=\"900\" height=\"900\" fetchpriority=\"high\">\n", esc(loc.Home.PenguinAlt))
		b.WriteString("          </div>\n")
		fmt.Fprintf(&b, "          <div class=\"float-card one\"><span class=\"chip\">%s</span><span>%s<small>%s</small></span></div>\n", svgShieldC, esc(loc.Home.Float1Title), esc(loc.Home.Float1Sub))
		fmt.Fprintf(&b, "          <div class=\"float-card two\"><span class=\"chip\">%s</span><span>%s<small>%s</small></span></div>\n", svgUser, esc(loc.Home.Float2Title), esc(loc.Home.Float2Sub))
		b.WriteString("        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section section-alt\">\n      <div class=\"container\">\n        <div class=\"section-header reveal\">\n")
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h2>%s</h2>\n          <p>%s</p>\n", esc(loc.Home.ServicesKicker), esc(loc.Home.ServicesH2), esc(loc.Home.ServicesLead))
		b.WriteString("        </div>\n        <div class=\"service-grid\">\n")
		fmt.Fprintf(&b, "          <a class=\"service-card reveal\" href=\"security.html\">\n            <div>\n              <h3>%s</h3>\n              <p>%s</p>\n              <span class=\"link-hint\">%s %s</span>\n            </div>\n            <img class=\"illu-thumb\" src=\"../assets/images/illu-security.svg\" alt=\"\" width=\"400\" height=\"320\" loading=\"lazy\">\n          </a>\n",
			esc(loc.Home.ServiceSecTitle), esc(loc.Home.ServiceSecText), esc(loc.Home.LearnMore), svgArrowSm)
		fmt.Fprintf(&b, "          <a class=\"service-card reveal\" data-delay=\"100\" href=\"administration.html\">\n            <div>\n              <h3>%s</h3>\n              <p>%s</p>\n              <span class=\"link-hint\">%s %s</span>\n            </div>\n            <img class=\"illu-thumb\" src=\"../assets/images/illu-admin.svg\" alt=\"\" width=\"400\" height=\"320\" loading=\"lazy\">\n          </a>\n",
			esc(loc.Home.ServiceAdmTitle), esc(loc.Home.ServiceAdmText), esc(loc.Home.LearnMore), svgArrowSm)
		b.WriteString("        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"section-header center reveal\">\n")
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h2>%s</h2>\n          <p>%s</p>\n", esc(loc.Home.CompareKicker), esc(loc.Home.CompareH2), esc(loc.Home.CompareLead))
		b.WriteString("        </div>\n        <div class=\"compare\">\n          <div class=\"compare-col compare-bad reveal\">\n")
		fmt.Fprintf(&b, "            <h3><span class=\"badge badge-no\">%s</span>%s</h3>\n            <ul>\n", svgNo, esc(loc.Home.CompareBadTitle))
		for _, item := range loc.Home.CompareBadItems {
			fmt.Fprintf(&b, "              <li><span class=\"badge badge-no\">%s</span>%s</li>\n", svgNo, esc(item))
		}
		b.WriteString("            </ul>\n          </div>\n          <div class=\"compare-col compare-good reveal\" data-delay=\"100\">\n")
		fmt.Fprintf(&b, "            <h3><span class=\"badge badge-ok\">%s</span>%s</h3>\n            <ul>\n", svgOk, esc(loc.Home.CompareGoodTitl))
		for _, item := range loc.Home.CompareGoodItms {
			fmt.Fprintf(&b, "              <li><span class=\"badge badge-ok\">%s</span>%s</li>\n", svgOk, esc(item))
		}
		b.WriteString("            </ul>\n          </div>\n        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section section-alt\">\n      <div class=\"container\">\n        <div class=\"section-header center reveal\">\n")
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h2>%s</h2>\n          <p>%s</p>\n", esc(loc.Home.StepsKicker), esc(loc.Home.StepsH2), esc(loc.Home.StepsLead))
		b.WriteString("        </div>\n        <div class=\"steps\">\n")
		delays := []string{"", ` data-delay="120"`, ` data-delay="240"`}
		for i, st := range loc.Home.Steps {
			fmt.Fprintf(&b, "          <div class=\"step reveal\"%s><h3>%s</h3><p>%s</p></div>\n", delays[i], esc(st.Title), esc(st.Text))
		}
		b.WriteString("        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"cta reveal\">\n          <div>\n")
		fmt.Fprintf(&b, "            <h2>%s</h2>\n            <p>%s</p>\n            <div class=\"cta-actions\">\n", esc(loc.Home.CTAH2), esc(loc.Home.CTAText))
		fmt.Fprintf(&b, "              <a href=\"tel:+436648585826\" class=\"btn btn-honey\">%s+43 664 8585826</a>\n", svgPhoneSm)
		fmt.Fprintf(&b, "              <a href=\"kontakt.html\" class=\"btn btn-ghost-light\">%s</a>\n", esc(loc.Home.CTAContactBtn))
		b.WriteString("            </div>\n          </div>\n          <img class=\"cta-penguin\" src=\"../assets/images/penguin-warm-480.webp\" alt=\"\" width=\"480\" height=\"480\" loading=\"lazy\">\n        </div>\n      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <section class=\"hero\">\n      <div class=\"hero-inner\">\n        <div class=\"hero-content\">\n")
		fmt.Fprintf(&b, "          <h1>%s<span class=\"accent\">%s</span>%s</h1>\n", esc(loc.Home.HeroH1Before), esc(loc.Home.HeroH1Accent), esc(loc.Home.HeroH1After))
		fmt.Fprintf(&b, "          <p class=\"lead\">%s</p>\n", esc(loc.Home.HeroLead))
		b.WriteString("          <div class=\"hero-buttons\">\n")
		fmt.Fprintf(&b, "            <a href=\"tel:+436648585826\" class=\"btn btn-phone\">%s %s</a>\n", svgPhoneSm, esc(loc.Home.BtnCall))
		fmt.Fprintf(&b, "            <a href=\"kontakt.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.Home.BtnCallback))
		fmt.Fprintf(&b, "            <a href=\"security.html\" class=\"btn btn-outline\">%s</a>\n", esc(loc.Home.BtnServices))
		b.WriteString("          </div>\n        </div>\n        <div class=\"hero-visual\">\n          <div class=\"penguin-box\">\n")
		fmt.Fprintf(&b, "            <img src=\"../assets/images/penguin.jpg\" alt=\"%s\" class=\"penguin-logo\" width=\"280\" height=\"280\">\n", esc(loc.Home.PenguinAlt))
		b.WriteString("          </div>\n        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"section-header\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n", esc(loc.Home.ServicesH2), esc(loc.Home.ServicesLead))
		b.WriteString("      </div>\n      <div class=\"grid grid-2\">\n")
		fmt.Fprintf(&b, "        <a class=\"card\" href=\"security.html\">\n          <div class=\"card-icon\" aria-hidden=\"true\">%s</div>\n          <h3>%s</h3>\n          <p>%s</p>\n          <span class=\"card-link-hint\">%s %s</span>\n        </a>\n",
			securityIcons[0], esc(loc.Home.ServiceSecTitle), esc(loc.Home.ServiceSecText), esc(loc.Home.LearnMore), svgArrowSm)
		fmt.Fprintf(&b, "        <a class=\"card\" href=\"administration.html\">\n          <div class=\"card-icon\" aria-hidden=\"true\"><svg class=\"icon\" viewBox=\"0 0 24 24\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"2\"><rect x=\"2\" y=\"3\" width=\"20\" height=\"14\" rx=\"2\"/><path d=\"M8 21h8M12 17v4\"/></svg></div>\n          <h3>%s</h3>\n          <p>%s</p>\n          <span class=\"card-link-hint\">%s %s</span>\n        </a>\n",
			esc(loc.Home.ServiceAdmTitle), esc(loc.Home.ServiceAdmText), esc(loc.Home.LearnMore), svgArrowSm)
		b.WriteString("      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"section-header\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n", esc(loc.Home.CompareH2), esc(loc.Home.CompareLead))
		b.WriteString("      </div>\n      <div class=\"compare\">\n        <div class=\"compare-col\">\n")
		fmt.Fprintf(&b, "          <h3><span class=\"badge-icon badge-no\" aria-hidden=\"true\">%s</span> %s</h3>\n          <ul>\n", svgNo, esc(loc.Home.CompareBadTitle))
		for _, item := range loc.Home.CompareBadItems {
			fmt.Fprintf(&b, "            <li><span class=\"badge-icon badge-no\" aria-hidden=\"true\">%s</span> %s</li>\n", svgNo, esc(item))
		}
		b.WriteString("          </ul>\n        </div>\n        <div class=\"compare-col\">\n")
		fmt.Fprintf(&b, "          <h3><span class=\"badge-icon badge-ok\" aria-hidden=\"true\">%s</span> %s</h3>\n          <ul>\n", svgOk, esc(loc.Home.CompareGoodTitl))
		for _, item := range loc.Home.CompareGoodItms {
			fmt.Fprintf(&b, "            <li><span class=\"badge-icon badge-ok\" aria-hidden=\"true\">%s</span> %s</li>\n", svgOk, esc(item))
		}
		b.WriteString("          </ul>\n        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"section-header\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n", esc(loc.Home.StepsH2), esc(loc.Home.StepsLead))
		b.WriteString("      </div>\n      <div class=\"steps\">\n")
		for _, st := range loc.Home.Steps {
			fmt.Fprintf(&b, "        <div class=\"step\"><h3>%s</h3><p>%s</p></div>\n", esc(st.Title), esc(st.Text))
		}
		b.WriteString("      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"cta\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n        <div class=\"cta-actions\">\n", esc(loc.Home.CTAH2), esc(loc.Home.CTAText))
		b.WriteString("          <a href=\"tel:+436648585826\" class=\"btn btn-phone\">+43 664 8585826</a>\n")
		fmt.Fprintf(&b, "          <a href=\"kontakt.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.Home.CTAContactBtn))
		b.WriteString("        </div>\n      </div>\n    </section>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func renderSecurity(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.Security.Title, loc.Security.MetaDesc, "security.html", "security.html", false, false, false))
	b.WriteString(renderHeader(th, loc, locales, "security.html"))

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"page-hero\">\n      <div class=\"container page-hero-inner\">\n        <div>\n")
		fmt.Fprintf(&b, "          <ol class=\"breadcrumb\" aria-label=\"%s\"><li><a href=\"index.html\">%s</a></li><li aria-current=\"page\">%s</li></ol>\n", esc(loc.Common.BreadcrumbAria), esc(loc.Common.NavHome), esc(loc.Common.NavSecurity))
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h1>%s</h1>\n          <p class=\"lead\">%s</p>\n", esc(loc.Security.Kicker), esc(loc.Security.H1), esc(loc.Security.Lead))
		fmt.Fprintf(&b, "        </div>\n        <img class=\"illu\" src=\"../assets/images/illu-security.svg\" alt=\"%s\" width=\"400\" height=\"320\">\n      </div>\n    </section>\n\n", esc(loc.Security.IlluAlt))

		b.WriteString("    <section class=\"section section-tight\">\n      <div class=\"container\">\n        <div class=\"story reveal\">\n")
		fmt.Fprintf(&b, "          <blockquote>%s</blockquote>\n          <div class=\"story-text\">\n            <p>%s</p>\n            <p>%s</p>\n            <strong>%s</strong>\n          </div>\n        </div>\n      </div>\n    </section>\n\n",
			esc(loc.Security.Quote), esc(loc.Security.StoryP1), esc(loc.Security.StoryP2), esc(loc.Security.StoryStrong))

		b.WriteString("    <section class=\"section section-alt\">\n      <div class=\"container\">\n        <div class=\"section-header reveal\">\n")
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h2>%s</h2>\n        </div>\n        <div class=\"feature-grid\">\n", esc(loc.Security.ServicesKicker), esc(loc.Security.ServicesH2))
		for i, c := range loc.Security.Cards {
			delay := (i % 4) * 70
			fmt.Fprintf(&b, "          <div class=\"card reveal\" data-delay=\"%d\">\n            <div class=\"card-icon\">%s</div>\n            <h3>%s</h3>\n            <p>%s</p>\n          </div>\n",
				delay, securityIcons[i], esc(c.Title), esc(c.Text))
		}
		b.WriteString("        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"cta reveal\">\n          <div>\n")
		fmt.Fprintf(&b, "            <h2>%s</h2>\n            <p>%s</p>\n            <div class=\"cta-actions\">\n", esc(loc.Security.CTAH2), esc(loc.Security.CTAText))
		fmt.Fprintf(&b, "              <a href=\"tel:+436648585826\" class=\"btn btn-honey\">%s%s</a>\n", svgPhoneSm, esc(loc.Security.CTACall))
		fmt.Fprintf(&b, "              <a href=\"kontakt.html\" class=\"btn btn-ghost-light\">%s</a>\n", esc(loc.Security.CTAContact))
		b.WriteString("            </div>\n          </div>\n          <img class=\"cta-penguin\" src=\"../assets/images/penguin-warm-480.webp\" alt=\"\" width=\"480\" height=\"480\" loading=\"lazy\">\n        </div>\n      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <div class=\"page-header\">\n")
		fmt.Fprintf(&b, "      <h1>%s</h1>\n      <p>%s</p>\n    </div>\n\n", esc(loc.Security.H1), esc(loc.Security.Lead))
		b.WriteString("    <section class=\"section\">\n      <div class=\"card\" style=\"margin-bottom:2rem;\">\n")
		fmt.Fprintf(&b, "        <p>%s %s</p>\n        <p style=\"margin-top:1rem;\">%s</p>\n        <p style=\"margin-top:1rem;\"><strong>%s</strong></p>\n      </div>\n\n",
			esc(loc.Security.Quote), esc(loc.Security.StoryP1), esc(loc.Security.StoryP2), esc(loc.Security.StoryStrong))
		fmt.Fprintf(&b, "      <div class=\"section-header\">\n        <h2>%s</h2>\n      </div>\n      <div class=\"grid grid-2\">\n", esc(loc.Security.ServicesH2))
		for i, c := range loc.Security.Cards {
			fmt.Fprintf(&b, "        <div class=\"card\">\n          <div class=\"card-icon\" aria-hidden=\"true\">%s</div>\n          <h3>%s</h3>\n          <p>%s</p>\n        </div>\n",
				securityIcons[i], esc(c.Title), esc(c.Text))
		}
		b.WriteString("      </div>\n    </section>\n\n    <section class=\"section\">\n      <div class=\"cta\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n        <div class=\"cta-actions\">\n", esc(loc.Security.CTAH2), esc(loc.Security.CTAText))
		fmt.Fprintf(&b, "          <a href=\"tel:+436648585826\" class=\"btn btn-phone\">%s</a>\n", esc(loc.Security.CTACall))
		fmt.Fprintf(&b, "          <a href=\"kontakt.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.Security.CTAContact))
		b.WriteString("        </div>\n      </div>\n    </section>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func renderAdministration(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.Administration.Title, loc.Administration.MetaDesc, "administration.html", "administration.html", false, false, false))
	b.WriteString(renderHeader(th, loc, locales, "administration.html"))

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"page-hero\">\n      <div class=\"container page-hero-inner\">\n        <div>\n")
		fmt.Fprintf(&b, "          <ol class=\"breadcrumb\" aria-label=\"%s\"><li><a href=\"index.html\">%s</a></li><li aria-current=\"page\">%s</li></ol>\n", esc(loc.Common.BreadcrumbAria), esc(loc.Common.NavHome), esc(loc.Common.NavAdministration))
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h1>%s</h1>\n          <p class=\"lead\">%s</p>\n", esc(loc.Administration.Kicker), esc(loc.Administration.H1), esc(loc.Administration.Lead))
		fmt.Fprintf(&b, "        </div>\n        <img class=\"illu\" src=\"../assets/images/illu-admin.svg\" alt=\"%s\" width=\"400\" height=\"320\">\n      </div>\n    </section>\n\n", esc(loc.Administration.IlluAlt))

		b.WriteString("    <section class=\"section section-tight\">\n      <div class=\"container\">\n        <div class=\"story reveal\">\n")
		fmt.Fprintf(&b, "          <blockquote>%s</blockquote>\n          <div class=\"story-text\">\n            <p>%s</p>\n            <strong>%s</strong>\n          </div>\n        </div>\n      </div>\n    </section>\n\n",
			esc(loc.Administration.Quote), esc(loc.Administration.StoryP1), esc(loc.Administration.StoryStrong))

		b.WriteString("    <section class=\"section section-alt\">\n      <div class=\"container\">\n        <div class=\"section-header reveal\">\n")
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h2>%s</h2>\n        </div>\n        <div class=\"feature-grid\">\n", esc(loc.Administration.ServicesKicker), esc(loc.Administration.ServicesH2))
		for i, c := range loc.Administration.Cards {
			delay := (i % 4) * 70
			fmt.Fprintf(&b, "          <div class=\"card reveal\" data-delay=\"%d\">\n            <div class=\"card-icon\">%s</div>\n            <h3>%s</h3>\n            <p>%s</p>\n          </div>\n",
				delay, adminIcons[i], esc(c.Title), esc(c.Text))
		}
		b.WriteString("        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"benefits\">\n")
		for i, bf := range loc.Administration.Benefits {
			fmt.Fprintf(&b, "          <div class=\"benefit reveal\" data-delay=\"%d\"><span class=\"badge badge-ok\">%s</span><div><strong>%s</strong>%s</div></div>\n",
				i*100, svgOk, esc(bf.Title), esc(bf.Text))
		}
		fmt.Fprintf(&b, "        </div>\n        <p class=\"note reveal\">%s</p>\n      </div>\n    </section>\n\n", esc(loc.Administration.Note))

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"cta reveal\">\n          <div>\n")
		fmt.Fprintf(&b, "            <h2>%s</h2>\n            <p>%s</p>\n            <div class=\"cta-actions\">\n", esc(loc.Administration.CTAH2), esc(loc.Administration.CTAText))
		fmt.Fprintf(&b, "              <a href=\"tel:+436648585826\" class=\"btn btn-honey\">%s%s</a>\n", svgPhoneSm, esc(loc.Administration.CTACall))
		fmt.Fprintf(&b, "              <a href=\"kontakt.html\" class=\"btn btn-ghost-light\">%s</a>\n", esc(loc.Administration.CTAContact))
		b.WriteString("            </div>\n          </div>\n          <img class=\"cta-penguin\" src=\"../assets/images/penguin-warm-480.webp\" alt=\"\" width=\"480\" height=\"480\" loading=\"lazy\">\n        </div>\n      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <div class=\"page-header\">\n")
		fmt.Fprintf(&b, "      <h1>%s</h1>\n      <p>%s</p>\n    </div>\n\n", esc(loc.Administration.H1), esc(loc.Administration.Lead))
		b.WriteString("    <section class=\"section\">\n      <div class=\"card\" style=\"margin-bottom:2rem;\">\n")
		fmt.Fprintf(&b, "        <p>%s</p>\n        <p style=\"margin-top:1rem;\">%s</p>\n        <p style=\"margin-top:1rem;\"><strong>%s</strong></p>\n      </div>\n\n",
			esc(loc.Administration.Quote), esc(loc.Administration.StoryP1), esc(loc.Administration.StoryStrong))
		fmt.Fprintf(&b, "      <div class=\"section-header\">\n        <h2>%s</h2>\n      </div>\n      <div class=\"grid grid-2\">\n", esc(loc.Administration.ServicesH2))
		for i, c := range loc.Administration.Cards {
			fmt.Fprintf(&b, "        <div class=\"card\">\n          <div class=\"card-icon\" aria-hidden=\"true\">%s</div>\n          <h3>%s</h3>\n          <p>%s</p>\n        </div>\n",
				adminIcons[i], esc(c.Title), esc(c.Text))
		}
		b.WriteString("      </div>\n    </section>\n\n    <section class=\"section\">\n      <div class=\"features\">\n")
		for _, bf := range loc.Administration.Benefits {
			fmt.Fprintf(&b, "        <div class=\"feature\">\n          <div class=\"feature-check\" aria-hidden=\"true\">%s</div>\n          <div><strong>%s</strong><p>%s</p></div>\n        </div>\n",
				svgOk, esc(bf.Title), esc(bf.Text))
		}
		fmt.Fprintf(&b, "      </div>\n      <p style=\"margin-top:1.5rem;color:var(--text-muted);\">%s</p>\n    </section>\n\n", esc(loc.Administration.Note))
		b.WriteString("    <section class=\"section\">\n      <div class=\"cta\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n        <div class=\"cta-actions\">\n", esc(loc.Administration.CTAH2), esc(loc.Administration.CTAText))
		fmt.Fprintf(&b, "          <a href=\"tel:+436648585826\" class=\"btn btn-phone\">%s</a>\n", esc(loc.Administration.CTACall))
		fmt.Fprintf(&b, "          <a href=\"kontakt.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.Administration.CTAContact))
		b.WriteString("        </div>\n      </div>\n    </section>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func renderReferences(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.References.Title, loc.References.MetaDesc, "referenzen.html", "referenzen.html", false, false, false))
	b.WriteString(renderHeader(th, loc, locales, "referenzen.html"))

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"page-hero\">\n      <div class=\"container page-hero-inner\">\n        <div>\n")
		fmt.Fprintf(&b, "          <ol class=\"breadcrumb\" aria-label=\"%s\"><li><a href=\"index.html\">%s</a></li><li aria-current=\"page\">%s</li></ol>\n", esc(loc.Common.BreadcrumbAria), esc(loc.Common.NavHome), esc(loc.Common.NavReferences))
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h1>%s</h1>\n          <p class=\"lead\">%s</p>\n", esc(loc.References.Kicker), esc(loc.References.H1), esc(loc.References.Lead))
		fmt.Fprintf(&b, "        </div>\n        <img class=\"illu\" src=\"../assets/images/illu-referenzen.svg\" alt=\"%s\" width=\"400\" height=\"320\">\n      </div>\n    </section>\n\n", esc(loc.References.IlluAlt))

		b.WriteString("    <section class=\"section section-tight\">\n      <div class=\"container\">\n        <div class=\"ref-grid\">\n")
		for i, rc := range refClients {
			delay := (i % 3) * 80
			fmt.Fprintf(&b, "          <div class=\"ref-item reveal\" data-delay=\"%d\"><span class=\"monogram\" aria-hidden=\"true\">%s</span>%s</div>\n", delay, rc.Mono, esc(rc.Name))
		}
		fmt.Fprintf(&b, "        </div>\n        <p class=\"note reveal\">%s</p>\n      </div>\n    </section>\n\n", esc(loc.References.Note))

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"cta reveal\">\n          <div>\n")
		fmt.Fprintf(&b, "            <h2>%s</h2>\n            <p>%s</p>\n            <div class=\"cta-actions\">\n", esc(loc.References.CTAH2), esc(loc.References.CTAText))
		fmt.Fprintf(&b, "              <a href=\"tel:+436648585826\" class=\"btn btn-honey\">%s+43 664 8585826</a>\n", svgPhoneSm)
		fmt.Fprintf(&b, "              <a href=\"kontakt.html\" class=\"btn btn-ghost-light\">%s</a>\n", esc(loc.References.CTAContact))
		b.WriteString("            </div>\n          </div>\n          <img class=\"cta-penguin\" src=\"../assets/images/penguin-warm-480.webp\" alt=\"\" width=\"480\" height=\"480\" loading=\"lazy\">\n        </div>\n      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <div class=\"page-header\">\n")
		fmt.Fprintf(&b, "      <h1>%s</h1>\n      <p>%s</p>\n    </div>\n\n    <section class=\"section\">\n      <div class=\"ref-list\">\n", esc(loc.References.H1), esc(loc.References.Lead))
		for _, rc := range refClients {
			fmt.Fprintf(&b, "        <div class=\"ref-item\">%s %s</div>\n", svgCheck2, esc(rc.Name))
		}
		fmt.Fprintf(&b, "      </div>\n      <p style=\"margin-top:2rem;color:var(--text-muted);text-align:center;\">%s</p>\n\n", esc(loc.References.Note))
		b.WriteString("      <div class=\"cta\" style=\"margin-top:2.5rem;\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n        <div class=\"cta-actions\">\n", esc(loc.References.CTAH2), esc(loc.References.CTAText))
		b.WriteString("          <a href=\"tel:+436648585826\" class=\"btn btn-phone\">+43 664 8585826</a>\n")
		fmt.Fprintf(&b, "          <a href=\"kontakt.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.References.CTAContact))
		b.WriteString("        </div>\n      </div>\n    </section>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func renderPartner(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.Partner.Title, loc.Partner.MetaDesc, "partner.html", "partner.html", false, false, false))
	b.WriteString(renderHeader(th, loc, locales, "partner.html"))

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"page-hero\">\n      <div class=\"container page-hero-inner\">\n        <div>\n")
		fmt.Fprintf(&b, "          <ol class=\"breadcrumb\" aria-label=\"%s\"><li><a href=\"index.html\">%s</a></li><li aria-current=\"page\">%s</li></ol>\n", esc(loc.Common.BreadcrumbAria), esc(loc.Common.NavHome), esc(loc.Common.NavPartner))
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h1>%s</h1>\n          <p class=\"lead\">%s</p>\n", esc(loc.Partner.Kicker), esc(loc.Partner.H1), esc(loc.Partner.Lead))
		fmt.Fprintf(&b, "        </div>\n        <img class=\"illu\" src=\"../assets/images/illu-partner.svg\" alt=\"%s\" width=\"400\" height=\"320\">\n      </div>\n    </section>\n\n", esc(loc.Partner.IlluAlt))

		b.WriteString("    <section class=\"section section-tight\">\n      <div class=\"container\">\n        <div class=\"partner-card reveal\">\n          <div class=\"partner-logo-box\">\n")
		b.WriteString("            <img src=\"../assets/images/malama-it-logo.jpg\" alt=\"Malama IT Logo\" width=\"800\" height=\"313\" loading=\"lazy\">\n")
		b.WriteString("          </div>\n          <div>\n")
		fmt.Fprintf(&b, "            <span class=\"kicker\">%s</span>\n            <h2>Malama IT</h2>\n            <p>%s</p>\n", esc(loc.Partner.MalamaKicker), esc(loc.Partner.MalamaText))
		fmt.Fprintf(&b, "            <a href=\"https://malama.at\" class=\"btn btn-outline\" target=\"_blank\" rel=\"noopener noreferrer\">%s %s</a>\n", esc(loc.Partner.MalamaCTA), svgArrowSm)
		b.WriteString("          </div>\n        </div>\n      </div>\n    </section>\n\n")

		b.WriteString("    <section class=\"section\">\n      <div class=\"container\">\n        <div class=\"cta reveal\">\n          <div>\n")
		fmt.Fprintf(&b, "            <h2>%s</h2>\n            <p>%s</p>\n            <div class=\"cta-actions\">\n", esc(loc.Partner.CTAH2), esc(loc.Partner.CTAText))
		fmt.Fprintf(&b, "              <a href=\"tel:+436648585826\" class=\"btn btn-honey\">%s%s</a>\n", svgPhoneSm, esc(loc.Partner.CTACall))
		fmt.Fprintf(&b, "              <a href=\"kontakt.html\" class=\"btn btn-ghost-light\">%s</a>\n", esc(loc.Partner.CTAContact))
		b.WriteString("            </div>\n          </div>\n          <img class=\"cta-penguin\" src=\"../assets/images/penguin-warm-480.webp\" alt=\"\" width=\"480\" height=\"480\" loading=\"lazy\">\n        </div>\n      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <div class=\"page-header\">\n")
		fmt.Fprintf(&b, "      <h1>%s</h1>\n      <p>%s</p>\n    </div>\n\n    <section class=\"section\">\n      <div class=\"card\" style=\"max-width:640px;margin:0 auto;text-align:center;\">\n", esc(loc.Partner.H1), esc(loc.Partner.Lead))
		b.WriteString("        <img src=\"../assets/images/Malama_IT_Logo.jpg\" alt=\"Malama IT Logo\" class=\"partner-logo\" width=\"220\" height=\"86\" loading=\"lazy\">\n")
		b.WriteString("        <h3>Malama IT</h3>\n")
		fmt.Fprintf(&b, "        <p style=\"color:var(--text-muted);margin-top:0.6rem;\">%s</p>\n", esc(loc.Partner.MalamaText))
		fmt.Fprintf(&b, "        <a href=\"https://malama.at\" class=\"btn btn-outline\" style=\"margin-top:1.35rem;\" target=\"_blank\" rel=\"noopener noreferrer\">%s</a>\n", esc(loc.Partner.MalamaCTA))
		b.WriteString("      </div>\n\n      <div class=\"cta\" style=\"margin-top:2.5rem;\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <p>%s</p>\n        <div class=\"cta-actions\">\n", esc(loc.Partner.CTAH2), esc(loc.Partner.CTAText))
		fmt.Fprintf(&b, "          <a href=\"tel:+436648585826\" class=\"btn btn-phone\">%s</a>\n", esc(loc.Partner.CTACall))
		fmt.Fprintf(&b, "          <a href=\"kontakt.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.Partner.CTAContact))
		b.WriteString("        </div>\n      </div>\n    </section>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func renderContact(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.Contact.Title, loc.Contact.MetaDesc, "kontakt.html", "kontakt.html", false, true, false))
	b.WriteString(renderHeader(th, loc, locales, "kontakt.html"))

	altchaStringsObj := map[string]string{
		"label":     loc.Contact.AltchaLabel,
		"verifying": loc.Contact.AltchaVerifying,
		"verified":  loc.Contact.AltchaVerified,
		"error":     loc.Contact.AltchaError,
	}
	altchaBytes, _ := json.Marshal(altchaStringsObj)
	// Single-quoted HTML attribute -> escape single quotes safely as &#39;
	altchaAttr := strings.ReplaceAll(string(altchaBytes), "'", "&#39;")

	contactJSBytes, _ := json.Marshal(loc.Contact.JS)
	contactJSJSON := strings.ReplaceAll(string(contactJSBytes), "</", "<\\/")

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"page-hero\">\n      <div class=\"container page-hero-inner\">\n        <div>\n")
		fmt.Fprintf(&b, "          <ol class=\"breadcrumb\" aria-label=\"%s\"><li><a href=\"index.html\">%s</a></li><li aria-current=\"page\">%s</li></ol>\n", esc(loc.Common.BreadcrumbAria), esc(loc.Common.NavHome), esc(loc.Common.NavContact))
		fmt.Fprintf(&b, "          <span class=\"kicker\">%s</span>\n          <h1>%s</h1>\n          <p class=\"lead\">%s</p>\n", esc(loc.Contact.Kicker), esc(loc.Contact.H1Warm), esc(loc.Contact.Lead))
		fmt.Fprintf(&b, "        </div>\n        <img class=\"illu\" src=\"../assets/images/illu-contact.svg\" alt=\"%s\" width=\"400\" height=\"320\">\n      </div>\n    </section>\n\n", esc(loc.Contact.IlluAlt))

		b.WriteString("    <section class=\"section section-tight\">\n      <div class=\"container contact-layout\">\n        <div class=\"form-card reveal\">\n")
		fmt.Fprintf(&b, "          <h2>%s</h2>\n          <p>%s</p>\n", esc(loc.Contact.FormH2), esc(loc.Contact.FormIntro))
		b.WriteString("          <form id=\"contact-form\" class=\"form\" novalidate>\n")
		b.WriteString("            <input type=\"hidden\" id=\"issued_at\" name=\"issued_at\" value=\"\">\n")
		b.WriteString("            <div class=\"hp-field\" aria-hidden=\"true\">\n              <label for=\"website\">Website</label>\n              <input type=\"text\" id=\"website\" name=\"website\" tabindex=\"-1\" autocomplete=\"off\">\n            </div>\n")
		b.WriteString("            <div class=\"form-row\">\n")
		fmt.Fprintf(&b, "              <div class=\"form-group\"><label for=\"name\">%s</label><input type=\"text\" id=\"name\" name=\"name\" required maxlength=\"120\" autocomplete=\"name\"></div>\n", esc(loc.Contact.LabelName))
		fmt.Fprintf(&b, "              <div class=\"form-group\"><label for=\"email\">%s</label><input type=\"email\" id=\"email\" name=\"email\" required maxlength=\"200\" autocomplete=\"email\"></div>\n", esc(loc.Contact.LabelEmail))
		b.WriteString("            </div>\n            <div class=\"form-row\">\n")
		fmt.Fprintf(&b, "              <div class=\"form-group\"><label for=\"phone\">%s</label><input type=\"tel\" id=\"phone\" name=\"phone\" maxlength=\"40\" autocomplete=\"tel\"></div>\n", esc(loc.Contact.LabelPhone))
		fmt.Fprintf(&b, "              <div class=\"form-group\"><label for=\"topic\">%s</label><select id=\"topic\" name=\"topic\">\n", esc(loc.Contact.LabelTopic))
		fmt.Fprintf(&b, "                <option value=\"rueckruf\">%s</option>\n", esc(loc.Contact.TopicCallback))
		fmt.Fprintf(&b, "                <option value=\"security\">%s</option>\n", esc(loc.Contact.TopicSecurity))
		fmt.Fprintf(&b, "                <option value=\"administration\">%s</option>\n", esc(loc.Contact.TopicAdministration))
		fmt.Fprintf(&b, "                <option value=\"sonstiges\">%s</option>\n", esc(loc.Contact.TopicOther))
		b.WriteString("              </select></div>\n            </div>\n")
		fmt.Fprintf(&b, "            <div class=\"form-group\"><label for=\"message\">%s</label><textarea id=\"message\" name=\"message\" required maxlength=\"5000\"></textarea></div>\n", esc(loc.Contact.LabelMessage))
		fmt.Fprintf(&b, "            <label class=\"form-check\"><input type=\"checkbox\" id=\"privacy\" name=\"privacy\" required><span>%s<a href=\"impressum.html#datenschutz\">%s</a>%s</span></label>\n",
			esc(loc.Contact.PrivacyBeforeLink), esc(loc.Contact.PrivacyLinkText), esc(loc.Contact.PrivacyAfterLink))
		fmt.Fprintf(&b, "            <div class=\"form-altcha\"><altcha-widget challengeurl=\"/api/altcha/challenge\" name=\"altcha\" language=\"%s\" hidelogo refetchonexpire strings='%s'></altcha-widget></div>\n", loc.Code, altchaAttr)
		b.WriteString("            <p id=\"altcha-help\" class=\"form-status\" data-kind=\"error\" hidden></p>\n")
		b.WriteString("            <p id=\"contact-status\" class=\"form-status\" hidden></p>\n")
		fmt.Fprintf(&b, "            <button type=\"submit\" id=\"contact-submit\" class=\"btn btn-primary form-submit\">%s %s</button>\n", esc(loc.Contact.SubmitBtn), svgArrowSm)
		fmt.Fprintf(&b, "            <p class=\"privacy-note\">%s%s</p>\n", svgLeaf, esc(loc.Contact.PrivacyNote))
		b.WriteString("          </form>\n        </div>\n\n")

		fmt.Fprintf(&b, "        <aside class=\"contact-aside\" aria-label=\"%s\">\n", esc(loc.Contact.AsideAria))
		fmt.Fprintf(&b, "          <div class=\"contact-card reveal\" data-delay=\"80\"><div class=\"card-icon\">%s</div><div><h3>%s</h3><a href=\"tel:+436648585826\">+43 664 8585826</a></div></div>\n", svgPhone, esc(loc.Contact.CardPhone))
		fmt.Fprintf(&b, "          <div class=\"contact-card reveal\" data-delay=\"160\"><div class=\"card-icon\">%s</div><div><h3>%s</h3><a href=\"mailto:preier@ppc.at\">preier@ppc.at</a></div></div>\n", svgMail, esc(loc.Contact.CardEmail))
		fmt.Fprintf(&b, "          <div class=\"contact-card reveal\" data-delay=\"240\"><div class=\"card-icon\">%s</div><div><h3>%s</h3><p>Sportplatzgasse 3<br>7441 Pilgersdorf</p></div></div>\n", svgPin, esc(loc.Contact.CardLocation))
		fmt.Fprintf(&b, "          <div class=\"contact-card reveal\" data-delay=\"320\"><div class=\"card-icon\">%s</div><div><h3>%s</h3><p>Ing. Wolfgang Preier</p></div></div>\n", svgUser, esc(loc.Contact.CardPerson))
		b.WriteString("        </aside>\n      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <div class=\"page-header\">\n")
		fmt.Fprintf(&b, "      <h1>%s</h1>\n      <p>%s</p>\n    </div>\n\n    <section class=\"section\">\n      <div class=\"contact-layout\">\n        <div class=\"card\">\n", esc(loc.Contact.H1Classic), esc(loc.Contact.Lead))
		fmt.Fprintf(&b, "          <h2 style=\"margin-bottom:1rem;color:var(--ink);font-size:1.35rem;\">%s</h2>\n", esc(loc.Contact.FormH2))
		b.WriteString("          <form id=\"contact-form\" class=\"form\" novalidate>\n")
		b.WriteString("            <input type=\"hidden\" id=\"issued_at\" name=\"issued_at\" value=\"\">\n")
		b.WriteString("            <div class=\"hp-field\" aria-hidden=\"true\"><label for=\"website\">Website</label><input type=\"text\" id=\"website\" name=\"website\" tabindex=\"-1\" autocomplete=\"off\"></div>\n")
		fmt.Fprintf(&b, "            <div class=\"form-group\"><label for=\"name\">%s</label><input type=\"text\" id=\"name\" name=\"name\" required maxlength=\"120\" autocomplete=\"name\"></div>\n", esc(loc.Contact.LabelName))
		fmt.Fprintf(&b, "            <div class=\"form-group\"><label for=\"email\">%s</label><input type=\"email\" id=\"email\" name=\"email\" required maxlength=\"200\" autocomplete=\"email\"></div>\n", esc(loc.Contact.LabelEmail))
		fmt.Fprintf(&b, "            <div class=\"form-group\"><label for=\"phone\">%s</label><input type=\"tel\" id=\"phone\" name=\"phone\" maxlength=\"40\" autocomplete=\"tel\"></div>\n", esc(loc.Contact.LabelPhone))
		fmt.Fprintf(&b, "            <div class=\"form-group\"><label for=\"topic\">%s</label><select id=\"topic\" name=\"topic\">\n", esc(loc.Contact.LabelTopic))
		fmt.Fprintf(&b, "              <option value=\"rueckruf\">%s</option>\n", esc(loc.Contact.TopicCallback))
		fmt.Fprintf(&b, "              <option value=\"security\">%s</option>\n", esc(loc.Contact.TopicSecurity))
		fmt.Fprintf(&b, "              <option value=\"administration\">%s</option>\n", esc(loc.Contact.TopicAdministration))
		fmt.Fprintf(&b, "              <option value=\"sonstiges\">%s</option>\n", esc(loc.Contact.TopicOther))
		b.WriteString("            </select></div>\n")
		fmt.Fprintf(&b, "            <div class=\"form-group\"><label for=\"message\">%s</label><textarea id=\"message\" name=\"message\" required maxlength=\"5000\"></textarea></div>\n", esc(loc.Contact.LabelMessage))
		fmt.Fprintf(&b, "            <label class=\"form-check\"><input type=\"checkbox\" id=\"privacy\" name=\"privacy\" required><span>%s<a href=\"impressum.html#datenschutz\">%s</a>%s</span></label>\n",
			esc(loc.Contact.PrivacyBeforeLink), esc(loc.Contact.PrivacyLinkText), esc(loc.Contact.PrivacyAfterLink))
		fmt.Fprintf(&b, "            <div class=\"form-altcha\"><altcha-widget challengeurl=\"/api/altcha/challenge\" name=\"altcha\" language=\"%s\" hidelogo refetchonexpire strings='%s'></altcha-widget></div>\n", loc.Code, altchaAttr)
		b.WriteString("            <p id=\"altcha-help\" class=\"form-status\" data-kind=\"error\" hidden></p>\n")
		b.WriteString("            <p id=\"contact-status\" class=\"form-status\" hidden></p>\n")
		fmt.Fprintf(&b, "            <button type=\"submit\" id=\"contact-submit\" class=\"btn btn-primary\">%s</button>\n", esc(loc.Contact.SubmitBtn))
		b.WriteString("          </form>\n        </div>\n\n        <div>\n          <div class=\"contact-grid\" style=\"grid-template-columns:1fr;\">\n")
		fmt.Fprintf(&b, "            <div class=\"card contact-card\"><div class=\"card-icon\" aria-hidden=\"true\">%s</div><h3>%s</h3><p><a href=\"tel:+436648585826\">+43 664 8585826</a></p></div>\n", svgPhone, esc(loc.Contact.CardPhone))
		fmt.Fprintf(&b, "            <div class=\"card contact-card\"><div class=\"card-icon\" aria-hidden=\"true\">%s</div><h3>%s</h3><p><a href=\"mailto:preier@ppc.at\">preier@ppc.at</a></p></div>\n", svgMail, esc(loc.Contact.CardEmail))
		fmt.Fprintf(&b, "            <div class=\"card contact-card\"><div class=\"card-icon\" aria-hidden=\"true\">%s</div><h3>%s</h3><p>Sportplatzgasse 3<br>7441 Pilgersdorf</p></div>\n", svgPin, esc(loc.Contact.CardLocation))
		b.WriteString("          </div>\n        </div>\n      </div>\n    </section>\n  </main>\n\n")
	}

	fmt.Fprintf(&b, "  <script id=\"contact-i18n\" type=\"application/json\">%s</script>\n", contactJSJSON)
	b.WriteString(renderFooter(th, loc, version, true))
	return b.String()
}

func renderImprint(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.Imprint.Title, loc.Imprint.MetaDesc, "impressum.html", "impressum.html", false, false, false))
	b.WriteString(renderHeader(th, loc, locales, "impressum.html"))

	if th.Warm {
		b.WriteString("  <main id=\"main\">\n    <section class=\"page-hero\">\n      <div class=\"container\">\n")
		fmt.Fprintf(&b, "        <ol class=\"breadcrumb\" aria-label=\"%s\"><li><a href=\"index.html\">%s</a></li><li aria-current=\"page\">%s</li></ol>\n", esc(loc.Common.BreadcrumbAria), esc(loc.Common.NavHome), esc(loc.Imprint.H1))
		fmt.Fprintf(&b, "        <span class=\"kicker\">%s</span>\n        <h1>%s</h1>\n      </div>\n    </section>\n", esc(loc.Imprint.Kicker), esc(loc.Imprint.H1))
		b.WriteString("    <section class=\"section section-tight\">\n      <div class=\"container legal\">\n")
		fmt.Fprintf(&b, "        <h2>%s</h2>\n        <div class=\"legal-card\">\n", esc(loc.Imprint.ImprintH2))
		fmt.Fprintf(&b, "          <p><strong>Penguin Power Communication</strong><br>%s Ing. Wolfgang Preier<br>Sportplatzgasse 3<br>7441 Pilgersdorf<br>%s</p>\n", esc(loc.Imprint.OwnerLabel), esc(loc.Imprint.Country))
		fmt.Fprintf(&b, "          <p>%s <a href=\"tel:+436648585826\">+43 664 8585826</a><br>%s <a href=\"mailto:preier@ppc.at\">preier@ppc.at</a><br>%s <a href=\"https://ppc.at\">https://ppc.at</a></p>\n", esc(loc.Imprint.PhoneLabel), esc(loc.Imprint.EmailLabel), esc(loc.Imprint.WebsiteLabel))
		b.WriteString("        </div>\n")
	} else {
		b.WriteString("  <main id=\"main\">\n    <div class=\"page-header\">\n")
		fmt.Fprintf(&b, "      <h1>%s</h1>\n    </div>\n\n    <section class=\"section legal\">\n      <h2>%s</h2>\n", esc(loc.Imprint.H1), esc(loc.Imprint.ImprintH2))
		fmt.Fprintf(&b, "      <p><strong>Penguin Power Communication</strong><br>%s Ing. Wolfgang Preier<br>Sportplatzgasse 3<br>7441 Pilgersdorf<br>%s</p>\n", esc(loc.Imprint.OwnerLabel), esc(loc.Imprint.Country))
		fmt.Fprintf(&b, "      <p>%s <a href=\"tel:+436648585826\">+43 664 8585826</a><br>%s <a href=\"mailto:preier@ppc.at\">preier@ppc.at</a><br>%s <a href=\"https://ppc.at\">https://ppc.at</a></p>\n", esc(loc.Imprint.PhoneLabel), esc(loc.Imprint.EmailLabel), esc(loc.Imprint.WebsiteLabel))
	}

	hOpen, hClose := "<h3>", "</h3>"
	if !th.Warm {
		hOpen, hClose = "<p><strong>", "</strong></p>"
	}
	fmt.Fprintf(&b, "        <p>%s<br>%s</p>\n", esc(loc.Imprint.VatLine), esc(loc.Imprint.BusinessLine))
	fmt.Fprintf(&b, "        <p>%s<br>%s<br>%s<a href=\"https://www.ris.bka.gv.at\" target=\"_blank\" rel=\"noopener noreferrer\">ris.bka.gv.at</a>%s</p>\n",
		esc(loc.Imprint.ChamberLine), esc(loc.Imprint.AuthorityLine), esc(loc.Imprint.LawPrefix), esc(loc.Imprint.LawSuffix))
	fmt.Fprintf(&b, "        <p>%s<a href=\"https://ec.europa.eu/consumers/odr\" target=\"_blank\" rel=\"noopener noreferrer\">https://ec.europa.eu/consumers/odr</a>%s</p>\n\n",
		esc(loc.Imprint.ODRBefore), esc(loc.Imprint.ODRAfter))

	fmt.Fprintf(&b, "        <h2 id=\"datenschutz\">%s</h2>\n", esc(loc.Imprint.PrivacyH2))
	fmt.Fprintf(&b, "        <p>%s<br>Ing. Wolfgang Preier, Penguin Power Communication, Sportplatzgasse 3, 7441 Pilgersdorf, %s <a href=\"mailto:preier@ppc.at\">preier@ppc.at</a>, %s <a href=\"tel:+436648585826\">+43 664 8585826</a>.</p>\n",
		esc(loc.Imprint.ControllerIntr), esc(loc.Imprint.EmailLabel), esc(loc.Imprint.PhoneLabel))
	fmt.Fprintf(&b, "        <p>%s</p>\n", esc(loc.Imprint.ContactDataP))
	fmt.Fprintf(&b, "        %s%s%s\n        <p>%s</p>\n", hOpen, esc(loc.Imprint.FormH3), hClose, esc(loc.Imprint.FormP))
	fmt.Fprintf(&b, "        %s%s%s\n        <ul>\n", hOpen, esc(loc.Imprint.PurposeH3), hClose)
	for _, it := range loc.Imprint.PurposeItems {
		fmt.Fprintf(&b, "          <li>%s</li>\n", esc(it))
	}
	b.WriteString("        </ul>\n")
	fmt.Fprintf(&b, "        %s%s%s\n        <p>%s</p>\n", hOpen, esc(loc.Imprint.HostingH3), hClose, esc(loc.Imprint.HostingP))
	fmt.Fprintf(&b, "        %s%s%s\n        <p>%s</p>\n", hOpen, esc(loc.Imprint.FontsH3), hClose, esc(loc.Imprint.FontsP))
	fmt.Fprintf(&b, "        %s%s%s\n        <p>%s<code>localStorage</code>%s</p>\n", hOpen, esc(loc.Imprint.CookiesH3), hClose, esc(loc.Imprint.CookiesPBefore), esc(loc.Imprint.CookiesPAfter))
	fmt.Fprintf(&b, "        %s%s%s\n        <p>%s</p>\n", hOpen, esc(loc.Imprint.RetentionH3), hClose, esc(loc.Imprint.RetentionP))
	fmt.Fprintf(&b, "        %s%s%s\n        <ul>\n", hOpen, esc(loc.Imprint.RightsH3), hClose)
	for _, it := range loc.Imprint.RightsItems {
		fmt.Fprintf(&b, "          <li>%s</li>\n", esc(it))
	}
	fmt.Fprintf(&b, "          <li>%s<a href=\"https://www.dsb.gv.at\" target=\"_blank\" rel=\"noopener noreferrer\">www.dsb.gv.at</a>%s</li>\n", esc(loc.Imprint.RightsDSBBef), esc(loc.Imprint.RightsDSBAft))
	b.WriteString("        </ul>\n")
	fmt.Fprintf(&b, "        <p>%s</p>\n", esc(loc.Imprint.PrivacyClosing))

	if th.Warm {
		b.WriteString("      </div>\n    </section>\n  </main>\n\n")
	} else {
		b.WriteString("    </section>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func render404(th Theme, loc *Locale, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString(renderHead(th, loc, locales, version, loc.NotFound.Title, loc.NotFound.MetaDesc, "404.html", "404.html", true, false, false))
	b.WriteString(renderHeader(th, loc, locales, ""))

	if th.Warm {
		b.WriteString("  <main id=\"main\" class=\"notfound\">\n    <div class=\"container\">\n")
		b.WriteString("      <img src=\"../assets/images/penguin-warm-480.webp\" alt=\"\" width=\"480\" height=\"480\">\n")
		fmt.Fprintf(&b, "      <span class=\"kicker\">%s</span>\n      <h1>%s</h1>\n      <p>%s</p>\n", esc(loc.NotFound.Kicker), esc(loc.NotFound.H1Warm), esc(loc.NotFound.Text))
		b.WriteString("      <div class=\"cta-actions\">\n")
		fmt.Fprintf(&b, "        <a href=\"index.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.NotFound.BtnHome))
		fmt.Fprintf(&b, "        <a href=\"tel:+436648585826\" class=\"btn btn-outline\">%s%s</a>\n", svgPhoneSm, esc(loc.NotFound.BtnCall))
		b.WriteString("      </div>\n    </div>\n  </main>\n\n")
	} else {
		b.WriteString("  <main id=\"main\" class=\"section\" style=\"min-height:70vh;display:flex;align-items:center;justify-content:center;\">\n    <div class=\"cta\" style=\"max-width:560px;width:100%;\">\n")
		b.WriteString("      <div class=\"penguin-box\" style=\"width:160px;height:160px;margin:0 auto 1.5rem;padding:0.75rem;\">\n")
		b.WriteString("        <img src=\"../assets/images/penguin.jpg\" alt=\"\" class=\"penguin-logo\" width=\"120\" height=\"120\">\n      </div>\n")
		fmt.Fprintf(&b, "      <h1 style=\"font-size:1.8rem;margin-bottom:0.5rem;\">%s</h1>\n      <p>%s</p>\n      <div class=\"cta-actions\">\n", esc(loc.NotFound.H1Classic), esc(loc.NotFound.Text))
		fmt.Fprintf(&b, "        <a href=\"index.html\" class=\"btn btn-primary\">%s</a>\n", esc(loc.NotFound.BtnHome))
		fmt.Fprintf(&b, "        <a href=\"tel:+436648585826\" class=\"btn btn-phone\">%s</a>\n", esc(loc.NotFound.BtnCall))
		b.WriteString("      </div>\n    </div>\n  </main>\n\n")
	}

	b.WriteString(renderFooter(th, loc, version, false))
	return b.String()
}

func renderRootIndex(th Theme, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"de\">\n<head>\n")
	b.WriteString("  <meta charset=\"UTF-8\">\n")
	b.WriteString("  <meta name=\"referrer\" content=\"strict-origin-when-cross-origin\">\n")
	fmt.Fprintf(&b, "  <meta http-equiv=\"Content-Security-Policy\" content=\"%s\">\n", cspPolicy)
	b.WriteString("  <meta http-equiv=\"X-Content-Type-Options\" content=\"nosniff\">\n")
	b.WriteString("  <script src=\"assets/js/theme-init.js\"></script>\n")
	b.WriteString("  <script src=\"assets/js/lang-redirect.js\" data-target-page=\"\"></script>\n")
	b.WriteString("  <noscript><meta http-equiv=\"refresh\" content=\"0; url=de/\"></noscript>\n")
	b.WriteString("  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	fmt.Fprintf(&b, "  <meta name=\"version\" content=\"%s\">\n", esc(version))
	fmt.Fprintf(&b, "  <meta name=\"theme-color\" content=\"%s\" media=\"(prefers-color-scheme: light)\">\n", th.ThemeColorLight)
	fmt.Fprintf(&b, "  <meta name=\"theme-color\" content=\"%s\" media=\"(prefers-color-scheme: dark)\">\n", th.ThemeColorDark)
	b.WriteString("  <title>Penguin Power Communication – Sprache wählen / Choose Language</title>\n")
	b.WriteString("  <meta name=\"description\" content=\"Penguin Power Communication – IT-Administration &amp; Security in Ostösterreich. Verfügbar in 22 europäischen Sprachen.\">\n")
	b.WriteString("  <link rel=\"canonical\" href=\"https://ppc.at/de/\">\n")
	b.WriteString(renderHreflangLinks("", locales))
	b.WriteString("  <link rel=\"icon\" href=\"assets/images/favicon.svg\" type=\"image/svg+xml\">\n")
	b.WriteString("  <link rel=\"manifest\" href=\"site.webmanifest\">\n")
	b.WriteString("  <link rel=\"preconnect\" href=\"https://fonts.bunny.net\">\n")
	fmt.Fprintf(&b, "  <link href=\"%s\" rel=\"stylesheet\">\n", th.FontHref)
	b.WriteString("  <link rel=\"stylesheet\" href=\"assets/css/style.css\">\n")
	b.WriteString("</head>\n<body>\n  <main class=\"lang-gateway\">\n")
	if th.Warm {
		b.WriteString("    <img src=\"assets/images/logo-light.png\" alt=\"Penguin Power Communication\" width=\"220\" height=\"117\" style=\"height:56px;width:auto;\">\n")
	} else {
		b.WriteString("    <img src=\"assets/images/logo.jpg\" alt=\"Penguin Power Communication\" style=\"height:56px;width:auto;border-radius:10px;\">\n")
	}
	b.WriteString("    <h1>Penguin Power Communication</h1>\n")
	b.WriteString("    <p class=\"lead\">Bitte Sprache wählen · Please choose your language</p>\n")
	b.WriteString("    <div class=\"lang-grid\">\n")
	for _, l := range locales {
		fmt.Fprintf(&b, "      <a class=\"lang-tile\" href=\"%s/\" hreflang=\"%s\" lang=\"%s\" data-lang-choice=\"%s\"><span class=\"lang-tile-badge\">%s</span><span>%s</span></a>\n",
			l.Code, l.Code, l.Code, l.Code, strings.ToUpper(l.Code), esc(l.NativeName))
	}
	b.WriteString("    </div>\n")
	fmt.Fprintf(&b, "    <p style=\"margin-top:2.5rem;font-size:0.88rem;opacity:0.7;\">ppc.at · v%s · <a href=\"tel:+436648585826\">+43 664 8585826</a></p>\n", esc(version))
	b.WriteString("  </main>\n  <script src=\"assets/js/main.js\"></script>\n</body>\n</html>\n")
	return b.String()
}

func renderLegacyRedirect(th Theme, pageFile, version string) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"de\">\n<head>\n")
	b.WriteString("  <meta charset=\"UTF-8\">\n")
	b.WriteString("  <meta name=\"referrer\" content=\"strict-origin-when-cross-origin\">\n")
	fmt.Fprintf(&b, "  <meta http-equiv=\"Content-Security-Policy\" content=\"%s\">\n", cspPolicy)
	b.WriteString("  <meta http-equiv=\"X-Content-Type-Options\" content=\"nosniff\">\n")
	b.WriteString("  <meta name=\"robots\" content=\"noindex, follow\">\n")
	fmt.Fprintf(&b, "  <meta name=\"version\" content=\"%s\">\n", esc(version))
	fmt.Fprintf(&b, "  <script src=\"assets/js/lang-redirect.js\" data-target-page=\"%s\"></script>\n", esc(pageFile))
	fmt.Fprintf(&b, "  <meta http-equiv=\"refresh\" content=\"0; url=de/%s\">\n", esc(pageFile))
	fmt.Fprintf(&b, "  <link rel=\"canonical\" href=\"%s/de/%s\">\n", siteBaseURL, esc(pageFile))
	b.WriteString("  <link rel=\"icon\" href=\"assets/images/favicon.svg\" type=\"image/svg+xml\">\n")
	b.WriteString("  <link rel=\"stylesheet\" href=\"assets/css/style.css\">\n")
	b.WriteString("  <title>Weiterleitung / Redirect | Penguin Power Communication</title>\n")
	b.WriteString("</head>\n<body>\n  <main class=\"lang-gateway\">\n")
	b.WriteString("    <h1>Penguin Power Communication</h1>\n")
	fmt.Fprintf(&b, "    <p class=\"lead\">Weiterleitung zu <a href=\"de/%s\">Deutsch (de/%s)</a> · Redirecting to <a href=\"en/%s\">English (en/%s)</a> · <a href=\"index.html?choose=1\">Alle Sprachen / All languages</a></p>\n",
		esc(pageFile), esc(pageFile), esc(pageFile), esc(pageFile))
	b.WriteString("  </main>\n</body>\n</html>\n")
	return b.String()
}

func renderRoot404(th Theme, locales []*Locale, version string) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"de\">\n<head>\n")
	b.WriteString("  <meta charset=\"UTF-8\">\n")
	b.WriteString("  <meta name=\"referrer\" content=\"strict-origin-when-cross-origin\">\n")
	fmt.Fprintf(&b, "  <meta http-equiv=\"Content-Security-Policy\" content=\"%s\">\n", cspPolicy)
	b.WriteString("  <meta http-equiv=\"X-Content-Type-Options\" content=\"nosniff\">\n")
	b.WriteString("  <script src=\"assets/js/theme-init.js\"></script>\n")
	b.WriteString("  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	b.WriteString("  <meta name=\"robots\" content=\"noindex\">\n")
	fmt.Fprintf(&b, "  <meta name=\"version\" content=\"%s\">\n", esc(version))
	fmt.Fprintf(&b, "  <meta name=\"theme-color\" content=\"%s\" media=\"(prefers-color-scheme: light)\">\n", th.ThemeColorLight)
	fmt.Fprintf(&b, "  <meta name=\"theme-color\" content=\"%s\" media=\"(prefers-color-scheme: dark)\">\n", th.ThemeColorDark)
	b.WriteString("  <title>404 – Seite nicht gefunden / Page Not Found | Penguin Power Communication</title>\n")
	b.WriteString("  <link rel=\"icon\" href=\"assets/images/favicon.svg\" type=\"image/svg+xml\">\n")
	b.WriteString("  <link rel=\"preconnect\" href=\"https://fonts.bunny.net\">\n")
	fmt.Fprintf(&b, "  <link href=\"%s\" rel=\"stylesheet\">\n", th.FontHref)
	b.WriteString("  <link rel=\"stylesheet\" href=\"assets/css/style.css\">\n")
	b.WriteString("</head>\n<body>\n  <main class=\"lang-gateway\">\n")
	b.WriteString("    <h1>404 – Seite nicht gefunden / Page Not Found</h1>\n")
	b.WriteString("    <p class=\"lead\">Diese Seite existiert nicht. Wählen Sie Ihre Sprache oder rufen Sie uns an (<a href=\"tel:+436648585826\">+43 664 8585826</a>).</p>\n")
	b.WriteString("    <div class=\"lang-grid\">\n")
	for _, l := range locales {
		fmt.Fprintf(&b, "      <a class=\"lang-tile\" href=\"%s/\" hreflang=\"%s\" lang=\"%s\" data-lang-choice=\"%s\"><span class=\"lang-tile-badge\">%s</span><span>%s</span></a>\n",
			l.Code, l.Code, l.Code, l.Code, strings.ToUpper(l.Code), esc(l.NativeName))
	}
	b.WriteString("    </div>\n")
	b.WriteString("  </main>\n  <script src=\"assets/js/main.js\"></script>\n</body>\n</html>\n")
	return b.String()
}

func renderSitemap(locales []*Locale) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\"\n")
	b.WriteString("        xmlns:xhtml=\"http://www.w3.org/1999/xhtml\">\n")
	for _, loc := range locales {
		for _, p := range indexablePages {
			urlStr := fmt.Sprintf("%s/%s/%s", siteBaseURL, loc.Code, p.Suffix)
			b.WriteString("  <url>\n")
			fmt.Fprintf(&b, "    <loc>%s</loc>\n", urlStr)
			for _, alt := range locales {
				fmt.Fprintf(&b, "    <xhtml:link rel=\"alternate\" hreflang=\"%s\" href=\"%s/%s/%s\"/>\n", alt.Code, siteBaseURL, alt.Code, p.Suffix)
			}
			fmt.Fprintf(&b, "    <xhtml:link rel=\"alternate\" hreflang=\"x-default\" href=\"%s/de/%s\"/>\n", siteBaseURL, p.Suffix)
			fmt.Fprintf(&b, "    <lastmod>%s</lastmod>\n", releaseDate)
			fmt.Fprintf(&b, "    <changefreq>%s</changefreq>\n", p.ChangeFreq)
			fmt.Fprintf(&b, "    <priority>%s</priority>\n", p.Priority)
			b.WriteString("  </url>\n")
		}
	}
	b.WriteString("</urlset>\n")
	return b.String()
}

func writeFile(path, content string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(fmt.Errorf("mkdir %s: %w", path, err))
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		panic(fmt.Errorf("write %s: %w", path, err))
	}
}

func validateXML(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				return nil
			}
			return err
		}
	}
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	version := mustReadVersion(root)
	locales := loadLocales(root)
	sitemap := renderSitemap(locales)
	if err := validateXML([]byte(sitemap)); err != nil {
		panic(fmt.Errorf("invalid sitemap XML: %w", err))
	}

	totalHTML := 0
	for _, th := range themes {
		baseDir := filepath.Join(root, th.Dir)
		// 1) Language subdirectories (22 x 8 = 176 files)
		for _, loc := range locales {
			langDir := filepath.Join(baseDir, loc.Code)
			writeFile(filepath.Join(langDir, "index.html"), renderIndex(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "security.html"), renderSecurity(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "administration.html"), renderAdministration(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "referenzen.html"), renderReferences(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "partner.html"), renderPartner(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "kontakt.html"), renderContact(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "impressum.html"), renderImprint(th, loc, locales, version))
			writeFile(filepath.Join(langDir, "404.html"), render404(th, loc, locales, version))
			totalHTML += 8
		}
		// 2) Root language gateway & legacy redirects & root 404
		writeFile(filepath.Join(baseDir, "index.html"), renderRootIndex(th, locales, version))
		writeFile(filepath.Join(baseDir, "404.html"), renderRoot404(th, locales, version))
		totalHTML += 2
		for _, p := range indexablePages[1:] {
			writeFile(filepath.Join(baseDir, p.File), renderLegacyRedirect(th, p.File, version))
			totalHTML++
		}
		// 3) Multilingual sitemap.xml
		writeFile(filepath.Join(baseDir, "sitemap.xml"), sitemap)
	}

	fmt.Printf("PPCWeb v%s generated successfully: %d languages, %d themes, %d HTML files + 2 multilingual sitemap.xml (%d URLs each).\n",
		version, len(locales), len(themes), totalHTML, len(locales)*len(indexablePages))

	checkedFiles, checkedLinks, err := verifySite(root, version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "VERIFICATION FAILED: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Verification PASSED: %d HTML files, %d internal links/assets, all JSON-LD, contact-i18n, ALTCHA strings, CSP & sitemaps valid.\n",
		checkedFiles, checkedLinks)
}

func verifySite(root, version string) (int, int, error) {
	reRef := regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	reJSON := regexp.MustCompile(`(?s)<script[^>]+type="application/(?:ld\+)?json"[^>]*>(.*?)</script>`)
	reAltcha := regexp.MustCompile(`strings='([^']+)'`)

	checkedFiles := 0
	checkedLinks := 0
	versionMeta := fmt.Sprintf(`<meta name="version" content="%s">`, version)

	for _, th := range themes {
		baseDir := filepath.Join(root, th.Dir)
		for _, forbidden := range []string{"el", "bg"} {
			if _, err := os.Stat(filepath.Join(baseDir, forbidden)); err == nil {
				return checkedFiles, checkedLinks, fmt.Errorf("forbidden language dir exists: %s/%s", th.Dir, forbidden)
			}
		}
		err := filepath.WalkDir(baseDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".html") {
				return err
			}
			checkedFiles++
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			txt := string(raw)
			if !strings.Contains(txt, "worker-src 'self' blob:") {
				return fmt.Errorf("missing blob worker CSP in %s", path)
			}
			if !strings.Contains(txt, versionMeta) {
				return fmt.Errorf("missing version meta %s in %s", version, path)
			}

			for _, m := range reRef.FindAllStringSubmatch(txt, -1) {
				ref := m[1]
				if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") ||
					strings.HasPrefix(ref, "mailto:") || strings.HasPrefix(ref, "tel:") ||
					strings.HasPrefix(ref, "#") || strings.HasPrefix(ref, "/api/") {
					continue
				}
				clean := strings.SplitN(strings.SplitN(ref, "#", 2)[0], "?", 2)[0]
				if clean == "" {
					continue
				}
				checkedLinks++
				var target string
				if strings.HasPrefix(clean, "/") {
					target = filepath.Join(baseDir, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
				} else {
					target = filepath.Join(filepath.Dir(path), filepath.FromSlash(clean))
				}
				if strings.HasSuffix(clean, "/") {
					target = filepath.Join(target, "index.html")
				}
				if _, err := os.Stat(target); err != nil {
					return fmt.Errorf("broken ref %q in %s (resolved %s)", ref, path, target)
				}
			}

			for _, jm := range reJSON.FindAllStringSubmatch(txt, -1) {
				var dummy any
				if err := json.Unmarshal([]byte(jm[1]), &dummy); err != nil {
					return fmt.Errorf("invalid embedded JSON in %s: %w", path, err)
				}
			}

			if d.Name() == "kontakt.html" && filepath.Dir(path) != baseDir {
				for _, topic := range []string{"rueckruf", "security", "administration", "sonstiges"} {
					if !strings.Contains(txt, fmt.Sprintf(`value="%s"`, topic)) {
						return fmt.Errorf("missing topic %q in %s", topic, path)
					}
				}
				if !strings.Contains(txt, `challengeurl="/api/altcha/challenge"`) {
					return fmt.Errorf("missing ALTCHA challengeurl in %s", path)
				}
				am := reAltcha.FindStringSubmatch(txt)
				if len(am) < 2 {
					return fmt.Errorf("missing ALTCHA strings in %s", path)
				}
				unesc := strings.ReplaceAll(am[1], "&#39;", "'")
				var dummy map[string]string
				if err := json.Unmarshal([]byte(unesc), &dummy); err != nil {
					return fmt.Errorf("invalid ALTCHA strings JSON in %s: %w", path, err)
				}
			}
			return nil
		})
		if err != nil {
			return checkedFiles, checkedLinks, err
		}
	}
	return checkedFiles, checkedLinks, nil
}
