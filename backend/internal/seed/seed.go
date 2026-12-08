package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Run wipes content tables and inserts the canonical EN+DE content.
// contact_submissions and contact_rate_limit are NOT touched.
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := truncateContent(ctx, tx); err != nil {
		return fmt.Errorf("truncate: %w", err)
	}
	if err := insertLocales(ctx, tx); err != nil {
		return fmt.Errorf("locales: %w", err)
	}
	if err := insertSiteSettings(ctx, tx); err != nil {
		return fmt.Errorf("site_settings: %w", err)
	}
	if err := insertHero(ctx, tx); err != nil {
		return fmt.Errorf("hero: %w", err)
	}
	if err := insertAbout(ctx, tx); err != nil {
		return fmt.Errorf("about: %w", err)
	}
	if err := insertSkills(ctx, tx); err != nil {
		return fmt.Errorf("skills: %w", err)
	}
	if err := insertProjects(ctx, tx); err != nil {
		return fmt.Errorf("projects: %w", err)
	}
	if err := insertExperiences(ctx, tx); err != nil {
		return fmt.Errorf("experiences: %w", err)
	}
	if err := insertContact(ctx, tx); err != nil {
		return fmt.Errorf("contact: %w", err)
	}
	if err := insertSocialLinks(ctx, tx); err != nil {
		return fmt.Errorf("social_links: %w", err)
	}

	return tx.Commit(ctx)
}

func truncateContent(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
		TRUNCATE TABLE
			social_links,
			contact,
			experience_translations, experiences,
			project_translations, projects,
			skill_items, skill_group_translations, skill_groups,
			about, hero, site_settings, locales
		RESTART IDENTITY CASCADE`)
	return err
}

func insertLocales(ctx context.Context, tx pgx.Tx) error {
	rows := []struct {
		Code      string
		Name      string
		IsDefault bool
	}{
		{"en", "English", true},
		{"de", "Deutsch", false},
	}
	for _, r := range rows {
		if _, err := tx.Exec(ctx,
			`INSERT INTO locales (code, name, is_default) VALUES ($1, $2, $3)`,
			r.Code, r.Name, r.IsDefault); err != nil {
			return err
		}
	}
	return nil
}

func insertSiteSettings(ctx context.Context, tx pgx.Tx) error {
	type s struct {
		locale, title, desc, og, cv string
	}
	rows := []s{
		{
			locale: "en",
			title:  "Nabeel Thurakkal | Senior Software Engineer",
			desc:   "Senior Software Engineer based in Ulm, Germany — 8+ years building scalable web applications with React, TypeScript, Node.js and design systems.",
			og:     "/og/og-image-en.png",
			cv:     "/cv/nabeel-thurakkal-en.pdf",
		},
		{
			locale: "de",
			title:  "Nabeel Thurakkal | Senior Software Engineer",
			desc:   "Senior Software Engineer aus Ulm, Deutschland – über 8 Jahre Erfahrung in skalierbaren Webanwendungen mit React, TypeScript, Node.js und Designsystemen.",
			og:     "/og/og-image-de.png",
			cv:     "/cv/nabeel-thurakkal-de.pdf",
		},
	}
	for _, r := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO site_settings (locale, site_title, site_description, og_image_path, cv_path)
			VALUES ($1, $2, $3, $4, $5)`,
			r.locale, r.title, r.desc, r.og, r.cv); err != nil {
			return err
		}
	}
	return nil
}

func insertHero(ctx context.Context, tx pgx.Tx) error {
	type h struct {
		locale, eyebrow, name, subtitle, ctaP, ctaS string
	}
	rows := []h{
		{
			locale:   "en",
			eyebrow:  "Senior Software Engineer · Web & Frontend · Ulm, Germany",
			name:     "Nabeel Thurakkal",
			subtitle: "8+ years building scalable web applications, from SaaS admin tools to AI-driven writing products — accessible components, fast pages and tested code.",
			ctaP:     "View Projects",
			ctaS:     "Download CV",
		},
		{
			locale:   "de",
			eyebrow:  "Senior Software Engineer · Web & Frontend · Ulm, Deutschland",
			name:     "Nabeel Thurakkal",
			subtitle: "Über 8 Jahre Erfahrung mit skalierbaren Webanwendungen – von SaaS-Admin-Tools bis zu KI-gestützten Schreibprodukten: barrierefreie Komponenten, schnelle Seiten und getesteter Code.",
			ctaP:     "Projekte ansehen",
			ctaS:     "Lebenslauf herunterladen",
		},
	}
	for _, r := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO hero (locale, eyebrow, name, subtitle, cta_primary_label, cta_secondary_label)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			r.locale, r.eyebrow, r.name, r.subtitle, r.ctaP, r.ctaS); err != nil {
			return err
		}
	}
	return nil
}

func insertAbout(ctx context.Context, tx pgx.Tx) error {
	enFacts, _ := json.Marshal([]map[string]string{
		{"label": "Location", "value": "Ulm, Germany — open to relocate", "kind": "text"},
		{"label": "Languages", "value": "English (Professional), German (B1)", "kind": "text"},
		{"label": "Experience", "value": "8+ Years", "kind": "text"},
		{"label": "Availability", "value": "Available immediately", "kind": "status"},
	})
	deFacts, _ := json.Marshal([]map[string]string{
		{"label": "Standort", "value": "Ulm, Deutschland – umzugsbereit", "kind": "text"},
		{"label": "Sprachen", "value": "Englisch (verhandlungssicher), Deutsch (B1)", "kind": "text"},
		{"label": "Erfahrung", "value": "8+ Jahre", "kind": "text"},
		{"label": "Verfügbarkeit", "value": "Ab sofort verfügbar", "kind": "status"},
	})
	rows := []struct {
		locale, heading, body string
		facts                 []byte
	}{
		{
			"en", "About Me",
			"Senior software engineer with 8+ years of building scalable web applications, from SaaS admin tools to AI-driven writing products. I care about what users never see but always feel: accessible components, fast pages, tested code and docs people actually read.\n\nI'm at my best owning an initiative end to end, from architecture and code review to deploying it and keeping it healthy in production. I work on both sides of the API — designing REST contracts and building Node.js/PostgreSQL backends — and I ship what I build, containerised with Docker and operated on Kubernetes.",
			enFacts,
		},
		{
			"de", "Über mich",
			"Senior Software Engineer mit über 8 Jahren Erfahrung in skalierbaren Webanwendungen – von SaaS-Admin-Tools bis zu KI-gestützten Schreibprodukten. Mir ist wichtig, was Nutzer nie sehen, aber immer spüren: barrierefreie Komponenten, schnelle Seiten, getesteter Code und Dokumentation, die wirklich gelesen wird.\n\nAm stärksten bin ich, wenn ich ein Vorhaben von Anfang bis Ende verantworte – von Architektur und Code-Review bis zum Deployment und dem stabilen Betrieb in Produktion. Ich arbeite auf beiden Seiten der API: Ich entwerfe REST-Schnittstellen und baue Backends mit Node.js und PostgreSQL – containerisiert mit Docker und betrieben auf Kubernetes.",
			deFacts,
		},
	}
	for _, r := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO about (locale, heading, body_md, quick_facts) VALUES ($1, $2, $3, $4)`,
			r.locale, r.heading, r.body, r.facts); err != nil {
			return err
		}
	}
	return nil
}

func insertSkills(ctx context.Context, tx pgx.Tx) error {
	type group struct {
		slug, icon string
		titleEN    string
		titleDE    string
		items      []string
	}
	groups := []group{
		{
			slug: "languages", icon: "code",
			titleEN: "Languages & Markup", titleDE: "Sprachen & Markup",
			items: []string{"TypeScript", "JavaScript (ES6+)", "HTML5", "CSS3", "Sass", "Less", "Responsive CSS", "MDX"},
		},
		{
			slug: "frontend", icon: "layers",
			titleEN: "Frontend", titleDE: "Frontend",
			items: []string{"React", "Next.js", "Redux", "TanStack Query", "Zustand", "Context API", "next-intl (i18n)"},
		},
		{
			slug: "backend", icon: "server",
			titleEN: "Backend & Data", titleDE: "Backend & Daten",
			items: []string{"Node.js", "PostgreSQL", "REST APIs", "GraphQL", "Strapi (headless CMS)"},
		},
		{
			slug: "design-systems", icon: "palette",
			titleEN: "Design Systems & UI", titleDE: "Designsysteme & UI",
			items: []string{"Design systems", "Storybook", "Tailwind CSS", "Radix UI", "shadcn/ui", "Styled-components", "Emotion JS", "Material UI", "Ant Design"},
		},
		{
			slug: "devops", icon: "terminal",
			titleEN: "Testing & DevOps", titleDE: "Testing & DevOps",
			items: []string{"Jest", "React Testing Library", "Playwright", "Unit & E2E testing", "Docker", "Kubernetes", "Linux", "Render", "Git", "GitHub Actions", "CI/CD pipelines", "Datadog"},
		},
		{
			slug: "practice", icon: "wrench",
			titleEN: "Engineering Practice", titleDE: "Arbeitsweise & Praxis",
			items: []string{"Web accessibility (WCAG)", "Performance optimisation", "Code & architecture reviews", "Mentoring", "Technical docs", "A/B testing", "AI voice agents (Retell)", "UI/UX design", "Figma", "Sketch", "Scrum"},
		},
	}
	for i, g := range groups {
		var groupID int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO skill_groups (slug, icon, display_order) VALUES ($1, $2, $3) RETURNING id`,
			g.slug, g.icon, i).Scan(&groupID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO skill_group_translations (group_id, locale, title) VALUES ($1, 'en', $2), ($1, 'de', $3)`,
			groupID, g.titleEN, g.titleDE); err != nil {
			return err
		}
		for j, label := range g.items {
			if _, err := tx.Exec(ctx, `
				INSERT INTO skill_items (group_id, label, display_order) VALUES ($1, $2, $3)`,
				groupID, label, j); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertProjects(ctx context.Context, tx pgx.Tx) error {
	type proj struct {
		slug, company, image string
		live, source         *string
		tags                 []string
		titleEN, descEN      string
		titleDE, descDE      string
		highlightsEN         []map[string]string
		highlightsDE         []map[string]string
	}
	ptr := func(s string) *string { return &s }
	projects := []proj{
		{
			slug:    "quillbot-com",
			company: "QuillBot",
			image:   "/images/projects/quillbot-com.svg",
			live:    ptr("https://quillbot.com"),
			tags:    []string{"React", "TypeScript", "Micro-frontend"},
			titleEN: "quillbot.com — Product Platform",
			descEN:  "Product-side work on QuillBot's flagship AI writing platform — micro-frontend migration of auth and monetisation surfaces, a Paraphraser Library refactor, and marketing UI feeding growth experiments.",
			titleDE: "quillbot.com — Produktplattform",
			descDE:  "Produktseitige Arbeit an QuillBots KI-Schreibplattform – Micro-Frontend-Migration der Login- und Monetarisierungsbereiche, Refactoring der Paraphraser-Library sowie Marketing-UI für Wachstumsexperimente.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Refactored the Paraphraser Library — custom React hooks, API integrations, performance and readability cleanup"},
				{"icon": "check", "text": "Micro-frontend migration of Login/Signup, Accounts, Premium and Upgrade surfaces"},
				{"icon": "check", "text": "Shipped sales popups and banners powering targeted marketing campaigns"},
				{"icon": "trending-up", "text": "Ran A/B tests via Amplitude to validate product hypotheses"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Refactoring der Paraphraser-Library – Custom Hooks, API-Integrationen, Performance- und Lesbarkeits-Cleanup"},
				{"icon": "check", "text": "Micro-Frontend-Migration von Login/Signup-, Account-, Premium- und Upgrade-Bereichen"},
				{"icon": "check", "text": "Sales-Popups und Banner für zielgerichtete Marketingkampagnen"},
				{"icon": "trending-up", "text": "A/B-Tests via Amplitude zur Validierung von Produkthypothesen"},
			},
		},
		{
			slug:    "cleartrip",
			company: "Cleartrip",
			image:   "/images/projects/cleartrip.svg",
			live:    ptr("https://www.cleartrip.com/flights"),
			tags:    []string{"React", "styled-components", "PWA"},
			titleEN: "Cleartrip — Flights, Hotels & Mobile PWA",
			descEN:  "Frontend revamp across Cleartrip's flight and hotel booking flows including the mobile PWA — modernising the React architecture and unifying the booking experience across verticals.",
			titleDE: "Cleartrip — Flüge, Hotels & Mobile PWA",
			descDE:  "Frontend-Neugestaltung der Flug- und Hotelbuchungsflows von Cleartrip inkl. der mobilen PWA – Modernisierung der React-Architektur und Vereinheitlichung der Buchungsoberflächen über Bereiche hinweg.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Frontend revamp and refactor of the Cleartrip Flights division on React + Bento"},
				{"icon": "check", "text": "Migrated Cleartrip Hotels home and detail pages to a PWA desktop experience"},
				{"icon": "check", "text": "Built booking-page UI components for the Cleartrip mobile PWA (React + styled-components)"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Frontend-Neugestaltung und Refactoring des Cleartrip-Flights-Bereichs mit React + Bento"},
				{"icon": "check", "text": "Migration der Cleartrip-Hotels-Start- und Detailseiten auf eine PWA-Desktop-Erfahrung"},
				{"icon": "check", "text": "UI-Komponenten für die Buchungsseiten der Cleartrip Mobile PWA (React + styled-components)"},
			},
		},
		{
			slug:    "uniqlo",
			company: "Fast Retailing (Uniqlo)",
			image:   "/images/projects/uniqlo.svg",
			live:    ptr("https://www.uniqlo.com/"),
			tags:    []string{"React", "Node.js", "JavaScript"},
			titleEN: "Uniqlo — Frontend Maintenance",
			descEN:  "Frontend maintenance and feature work for Uniqlo (Fast Retailing) during my QBurst engagement — a high-traffic global e-commerce storefront.",
			titleDE: "Uniqlo — Frontend-Wartung",
			descDE:  "Frontend-Wartung und Feature-Entwicklung für Uniqlo (Fast Retailing) im Rahmen meiner Tätigkeit bei QBurst – ein stark frequentierter globaler E-Commerce-Storefront.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Frontend maintenance and feature development on the Uniqlo storefront"},
				{"icon": "check", "text": "Delivered as part of the QBurst engineering team"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Frontend-Wartung und Feature-Entwicklung im Uniqlo-Storefront"},
				{"icon": "check", "text": "Umgesetzt im Rahmen des QBurst-Engineering-Teams"},
			},
		},
		{
			slug:    "styleq",
			company: "QuillBot",
			image:   "/images/projects/styleq.svg",
			tags:    []string{"React", "TypeScript", "Storybook"},
			titleEN: "StyleQ Design System",
			descEN:  "A WCAG-compliant design system built with React and TypeScript, powering QuillBot's Paraphraser, Grammar Checker, Summarizer and other AI writing tools across their entire user base.",
			titleDE: "StyleQ Designsystem",
			descDE:  "Ein WCAG-konformes Designsystem mit React und TypeScript, das QuillBots Paraphraser, Grammar Checker, Summarizer und weitere KI-Schreibtools über die gesamte Nutzerbasis hinweg unterstützt.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Revamped Paraphraser, Grammar Checker, Summarizer and other product pages onto the new DS"},
				{"icon": "check", "text": "WCAG compliance improved accessibility and UX across platforms"},
				{"icon": "check", "text": "Storybook documentation for team-wide adoption"},
				{"icon": "trending-up", "text": "Improved conversion rate, interface aesthetics and revenue"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Überarbeitung von Paraphraser, Grammar Checker, Summarizer und weiteren Produktseiten auf das neue DS"},
				{"icon": "check", "text": "WCAG-Konformität für bessere Barrierefreiheit und UX über Plattformen hinweg"},
				{"icon": "check", "text": "Storybook-Dokumentation für die teamweite Adoption"},
				{"icon": "trending-up", "text": "Verbesserte Conversion-Rate, Interface-Ästhetik und Umsatz"},
			},
		},
		{
			slug:    "styleq-icons",
			company: "QuillBot",
			image:   "/images/projects/styleq-icons.svg",
			tags:    []string{"React", "TypeScript", "SVG"},
			titleEN: "styleq-icons",
			descEN:  "An extensive icon library shipped alongside StyleQ, enhancing the visual language and usability of QuillBot's interface across product surfaces.",
			titleDE: "styleq-icons",
			descDE:  "Eine umfangreiche Icon-Bibliothek als Teil von StyleQ, die die Bildsprache und Usability der QuillBot-Oberfläche über alle Produktbereiche stärkt.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Icons packaged as tree-shakeable React components"},
				{"icon": "check", "text": "Unified iconography across QuillBot's family of AI writing tools"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Icons als tree-shakeable React-Komponenten"},
				{"icon": "check", "text": "Einheitliche Bildsprache über QuillBots Familie von KI-Schreibtools hinweg"},
			},
		},
		{
			slug:    "bento",
			company: "Cleartrip",
			image:   "/images/projects/bento.svg",
			live:    ptr("https://ctbento-v1.netlify.app/"),
			tags:    []string{"React", "SCSS", "Gatsby", "Storybook"},
			titleEN: "Bento Design System",
			descEN:  "A component library and design system built from scratch for Cleartrip with React, SCSS, Gatsby and Storybook — the foundation the Cleartrip Flights revamp was built on.",
			titleDE: "Bento Designsystem",
			descDE:  "Eine von Grund auf für Cleartrip entwickelte Komponentenbibliothek und Designsystem mit React, SCSS, Gatsby und Storybook – die Basis der Cleartrip-Flights-Neugestaltung.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Built the component library from scratch — React, SCSS, Gatsby, Storybook"},
				{"icon": "check", "text": "Storybook documentation supporting team-wide adoption"},
				{"icon": "check", "text": "Powered the Cleartrip Flights frontend revamp"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Aufbau der Komponentenbibliothek von Grund auf – React, SCSS, Gatsby, Storybook"},
				{"icon": "check", "text": "Storybook-Dokumentation für die teamweite Adoption"},
				{"icon": "check", "text": "Basis für die Frontend-Neugestaltung von Cleartrip Flights"},
			},
		},
		{
			slug:    "stormbreaker",
			company: "Open Source",
			image:   "/images/projects/stormbreaker.svg",
			live:    ptr("https://stormbreaker-v2.netlify.app/"),
			source:  ptr("https://github.com/thurakkal92"),
			tags:    []string{"React", "Emotion JS"},
			titleEN: "Stormbreaker",
			descEN:  "An MIT-licensed component library focused on developer experience and ease of customization via Emotion JS.",
			titleDE: "Stormbreaker",
			descDE:  "Eine MIT-lizenzierte Komponentenbibliothek mit Fokus auf Developer Experience und einfache Anpassbarkeit über Emotion JS.",
			highlightsEN: []map[string]string{
				{"icon": "check", "text": "Accessible and customizable components"},
				{"icon": "star", "text": "Community-driven development"},
			},
			highlightsDE: []map[string]string{
				{"icon": "check", "text": "Barrierefreie und anpassbare Komponenten"},
				{"icon": "star", "text": "Community-getriebene Entwicklung"},
			},
		},
	}
	for i, p := range projects {
		hlEN, _ := json.Marshal(p.highlightsEN)
		hlDE, _ := json.Marshal(p.highlightsDE)

		var id int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO projects (slug, company, image_path, live_url, source_url, tags, display_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			p.slug, p.company, p.image, p.live, p.source, p.tags, i).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO project_translations (project_id, locale, title, description, highlights)
			VALUES ($1, 'en', $2, $3, $4), ($1, 'de', $5, $6, $7)`,
			id, p.titleEN, p.descEN, hlEN, p.titleDE, p.descDE, hlDE); err != nil {
			return err
		}
	}
	return nil
}

func insertExperiences(ctx context.Context, tx pgx.Tx) error {
	type xp struct {
		company           string
		start             time.Time
		end               *time.Time
		location          *string
		roleEN, summaryEN string
		roleDE, summaryDE string
	}
	ptrTime := func(y int, m time.Month) *time.Time {
		t := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
		return &t
	}
	ptr := func(s string) *string { return &s }

	xps := []xp{
		{
			company:   "Praxis Management Web App",
			start:     time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
			end:       nil,
			location:  ptr("Freelance · Ulm, Germany"),
			roleEN:    "Full-Stack Engineer (Freelance)",
			summaryEN: "Building a neurology clinic's multilingual website and practice management platform with Next.js 15, React 19 and Strapi 5 — booking API, FullCalendar staff calendar, role-based admin permissions and a Retell AI voice assistant that handles appointments by phone. Deployed to Render as config-as-code on PostgreSQL (Neon).",
			roleDE:    "Full-Stack Engineer (freiberuflich)",
			summaryDE: "Entwicklung einer mehrsprachigen Website und Praxisverwaltungsplattform für eine neurologische Praxis mit Next.js 15, React 19 und Strapi 5 – Buchungs-API, FullCalendar-Teamkalender, rollenbasierte Admin-Rechte und ein Retell-KI-Sprachassistent, der Termine telefonisch bearbeitet. Deployment auf Render als Config-as-Code mit PostgreSQL (Neon).",
		},
		{
			company:   "P19 GmbH",
			start:     time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC),
			end:       ptrTime(2025, 7),
			location:  ptr("Hybrid · Ulm, Germany"),
			roleEN:    "Senior Frontend Developer",
			summaryEN: "Built a super admin dashboard from scratch with React, React Query and Context API, along with its Node.js, TypeScript and PostgreSQL backend. Refactored the chat start page with React Query for faster, more efficient data fetching.",
			roleDE:    "Senior Frontend-Entwickler",
			summaryDE: "Komplette Neuentwicklung eines Super-Admin-Dashboards mit React, React Query und Context API samt Backend mit Node.js, TypeScript und PostgreSQL. Refactoring der Chat-Startseite mit React Query für schnelleres und effizienteres Datenladen.",
		},
		{
			company:   "QuillBot",
			start:     time.Date(2022, 3, 1, 0, 0, 0, 0, time.UTC),
			end:       ptrTime(2024, 8),
			location:  ptr("Remote"),
			roleEN:    "Senior Frontend Developer",
			summaryEN: "Led the build of StyleQ, QuillBot's WCAG-accessible design system in React and TypeScript, and moved all product pages onto it — improving user experience, conversion rate and revenue. Led UI/UX decisions, wrote the Storybook documentation, mentored junior engineers, and ran A/B tests with Amplitude.",
			roleDE:    "Senior Frontend-Entwickler",
			summaryDE: "Leitung der Entwicklung von StyleQ, QuillBots WCAG-konformem Designsystem in React und TypeScript, und Migration sämtlicher Produktseiten darauf – mit spürbaren Verbesserungen bei Nutzererlebnis, Conversion-Rate und Umsatz. Verantwortung für UI/UX-Entscheidungen, Storybook-Dokumentation, Mentoring von Junior-Entwicklern und A/B-Tests mit Amplitude.",
		},
		{
			company:   "Cleartrip",
			start:     time.Date(2018, 8, 1, 0, 0, 0, 0, time.UTC),
			end:       ptrTime(2022, 3),
			location:  ptr("Remote"),
			roleEN:    "Senior UI Engineer",
			summaryEN: "Built Cleartrip's Bento component library from scratch with React, SCSS, Gatsby and Storybook, then used it to revamp the flights frontend. Built the UI components for every hotel booking page in the mobile PWA and migrated the hotels pages to the desktop PWA.",
			roleDE:    "Senior UI Engineer",
			summaryDE: "Aufbau von Cleartrips Komponentenbibliothek „Bento“ von Grund auf mit React, SCSS, Gatsby und Storybook und anschließende Überarbeitung des Flug-Frontends damit. Entwicklung der UI-Komponenten aller Hotelbuchungsseiten der mobilen PWA sowie Migration der Hotelseiten in die Desktop-PWA.",
		},
		{
			company:   "QBurst Technologies",
			start:     time.Date(2014, 11, 1, 0, 0, 0, 0, time.UTC),
			end:       ptrTime(2018, 7),
			location:  nil,
			roleEN:    "Senior Frontend Engineer",
			summaryEN: "Joined as a Software Engineer in 2014. Maintained Millicom TIGO's React and Node.js application, built push notifications for SPOT M3 in React Native, and delivered the frontend of a business-forecasting platform for Takamol Holdings. Shipped W3C-compliant, cross-browser pages in daily Scrum teams.",
			roleDE:    "Senior Frontend Engineer",
			summaryDE: "Einstieg 2014 als Software Engineer. Betreuung der React- und Node.js-Anwendung von Millicom TIGO, Entwicklung von Push-Benachrichtigungen für SPOT M3 mit React Native sowie des Frontends einer Business-Forecasting-Plattform für Takamol Holdings. Auslieferung W3C-konformer, browserübergreifender Seiten in täglichen Scrum-Teams.",
		},
	}

	for i, x := range xps {
		var id int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO experiences (company, start_date, end_date, location, display_order)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			x.company, x.start, x.end, x.location, i).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO experience_translations (experience_id, locale, role, summary)
			VALUES ($1, 'en', $2, $3), ($1, 'de', $4, $5)`,
			id, x.roleEN, x.summaryEN, x.roleDE, x.summaryDE); err != nil {
			return err
		}
	}
	return nil
}

func insertContact(ctx context.Context, tx pgx.Tx) error {
	type c struct {
		locale, heading, sub, nameL, emailL, msgL, submitL, success, errMsg string
	}
	rows := []c{
		{
			locale:  "en",
			heading: "Get In Touch",
			sub:     "Open for new opportunities and collaborations. Let's build something precise.",
			nameL:   "Name", emailL: "Email", msgL: "Message", submitL: "Send Message",
			success: "Thanks — your message is on its way. I'll get back to you soon.",
			errMsg:  "Something went wrong. Please try again or email me directly.",
		},
		{
			locale:  "de",
			heading: "Kontakt aufnehmen",
			sub:     "Offen für neue Möglichkeiten und Kooperationen. Lass uns gemeinsam etwas Präzises bauen.",
			nameL:   "Name", emailL: "E-Mail", msgL: "Nachricht", submitL: "Nachricht senden",
			success: "Danke – deine Nachricht ist unterwegs. Ich melde mich bald.",
			errMsg:  "Etwas ist schiefgelaufen. Bitte versuche es erneut oder schreibe mir direkt eine E-Mail.",
		},
	}
	for _, r := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO contact (locale, heading, subheading, form_name_label, form_email_label,
				form_message_label, form_submit_label, success_message, error_message)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			r.locale, r.heading, r.sub, r.nameL, r.emailL, r.msgL, r.submitL, r.success, r.errMsg); err != nil {
			return err
		}
	}
	return nil
}

func insertSocialLinks(ctx context.Context, tx pgx.Tx) error {
	rows := []struct {
		kind, href, label string
		order             int
	}{
		{"email", "mailto:nabeel@thurakkal.com", "Email", 0},
		{"linkedin", "https://linkedin.com/in/nabeelthurakkal", "LinkedIn", 1},
		{"github", "https://github.com/thurakkal92", "GitHub", 2},
	}
	for _, r := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO social_links (kind, href, display_label, display_order)
			VALUES ($1, $2, $3, $4)`,
			r.kind, r.href, r.label, r.order); err != nil {
			return err
		}
	}
	return nil
}
