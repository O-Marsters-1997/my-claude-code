# Sources

Where to look, how to reach each site, and how to get an image out of it. The sites below are a starting point, not the limit: every board also runs an open web search for the problem, because blogs, case studies, pattern libraries and roundup posts often collect better examples than any single gallery.

## Free before paid

Use free sources first. A site that needs a paid plan for basic searching (marked **paid** below) goes last: use it only if the user says they have an account, or the free sources come up short, and even then the user must be logged in to it in Chrome. Don't build the plan around it, and never ask the user to sign up.

## Reaching a site

- **MCP**: if a site's MCP server is connected (check the tool list), prefer it. It returns structured results and real images.
- **Browser**: the `claude-in-chrome` tools. Load them in one ToolSearch call (`tabs_context_mcp`, `tabs_create_mcp`, `navigate`, `get_page_text`, `javascript_tool`, `computer`). Open a new tab, use the site's own search URL, then read result links and image URLs with `javascript_tool` rather than clicking through.
- **Web search**: `WebSearch` for open searches and for `site:` searches on sites with poor built-in search. Open promising results in the browser to get the images.
- **Fetch / curl**: only for sites that serve plain HTML and images.

## Getting the image

In order of preference:

1. **The page's own image**: on a shot, screen or article page, read `meta[property="og:image"]` or the relevant `img` with `javascript_tool`, then `curl -L -o img/<site>-<n>.<ext> "<url>"`. Image CDNs are fetchable even where the page isn't. For an article with several examples, take the image of the one example you're keeping, not the article's header.
2. **A live-site screenshot**: for galleries that link to real websites, and for public product pages, screenshot the live page with headless Chrome:
   ```
   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --hide-scrollbars \
     --window-size=1440,900 --screenshot=img/<site>-<n>.png "<url>"
   ```
   The live site may have changed since it was featured; credit the gallery and the site.
3. If neither works for one candidate, drop it and take the next. Every kept card has an image.

## Open web search

Run two or three plain searches for the problem itself, alongside the site searches. Phrase them the way someone writes about it:

- `<screen> UI examples` / `best <screen> designs <year>`: roundup posts that collect real products' screens
- `<screen> UX case study` / `redesigning <screen>`: case studies with before/after screens and reasoning
- `<screen> design pattern` / `<screen> best practices`: pattern libraries and UX articles, which also show what to avoid
- `<product type> <screen>` (e.g. "treasury app login"): real products in the user's space

Good finds this way: UX Collective and other Medium publications, Smashing Magazine, Nielsen Norman Group articles, growth.design case studies, designers' portfolio case studies, and public design system docs (Material, Polaris, Atlassian, Carbon, GOV.UK) whose pattern pages show the problem solved with reasoning. Credit the original product or creator in the card, and the article as the source link.

Skip SEO listicles that only embed other people's Dribbble shots without credit: go to the original shot instead.

## Sites

| Site | Cost | Reach | Good for | Query tips |
|---|---|---|---|---|
| **Dribbble** (dribbble.com) | free | Browser; blocks plain fetch | Visual direction, polish, colour and type ideas. Often concept work, not shipped. | `dribbble.com/search/<terms>`. Short terms: "login dark", "analytics dashboard". Treat as mood, not as proof a pattern works. |
| **Behance** (behance.net) | free | Browser; blocks plain fetch | Full case studies with many screens and a design rationale. | Search "<product type> UI"; one project can yield several cards, but count it once per section. |
| **21st.dev** | free | Browser or fetch | Real React/Tailwind components (often shadcn-based) the user can install. Great for developers. | Search by component ("pricing table", "sign in"). Link the component page so the user can copy it. |
| **Collect UI** (collectui.com) | free | Fetch or browser | Dribbble shots grouped by Daily UI category. Fast for common screens. | Browse the category (`collectui.com/challenges/<name>`). |
| **Design system docs** (Material, Polaris, Atlassian, Carbon, GOV.UK) | free | Fetch or browser | Shipped patterns with usage guidance: forms, empty states, tables, errors. | Search the docs for the pattern; screenshot the example, not the prose. |
| **Product sites and public apps** | free | Browser, headless screenshot | The real thing: competitors' and peers' public screens (login, pricing, docs). | Find via web search "<product type> app"; only public pages, never behind the user's own accounts. |
| **Awwwards** (awwwards.com) | free | Browser | Ambitious marketing sites, motion, typography. | Use for landing and marketing problems; rarely for app UI. |
| **Land-book** (land-book.com) | free | Browser | Landing pages filtered by industry and style. | Filter by category (SaaS, fintech); screenshot the live site. |
| **Godly** (godly.website) | free | Browser | Curated, very polished web design. | Good for brand-heavy landing pages. |
| **SaaS Landing Page** (saaslandingpage.com) | free | Fetch or browser | SaaS landing sections grouped by type (pricing, hero, testimonials). | Pick the section type that matches the problem. |
| **Lapa Ninja** (lapa.ninja) | free | Fetch or browser | Landing pages by category. | Alternative to Land-book. |
| **Mobbin** (mobbin.com) | **paid** | MCP or browser, logged in | Shipped app screens and flows, iOS/Android/web. | Only with an account. Search by screen type, filter platform. |
| **Refero** (refero.design) | **paid** | Browser, logged in | Shipped web app screens by pattern. | Only with an account. |
| **Page Flows** (pageflows.com) | **paid** | Browser, logged in | Recorded end-to-end flows. | Only with an account; for sequence problems. |

Free tiers and pricing change; if a site marked free now gates search, treat it as paid and note it in `brief.md`.

## Choosing sources

- Product UI problems (a screen inside an app): open web search for case studies and real products, design system docs for the pattern, then Dribbble, Behance or 21st.dev for polish.
- Landing and marketing pages: Land-book, Godly, SaaS Landing Page, Awwwards, plus real competitor sites.
- Component-level problems (a table, a picker): 21st.dev and design system docs first.
- Native mobile: Dribbble and Behance with "iOS" or "Android" in the terms, app case studies from web search, and Apple's and Google's design guidance. Skip desktop web galleries.

Mix shipped work with concept work and say which is which on the card: a concept shot is a mood, a shipped screen is evidence the pattern survives real users.
