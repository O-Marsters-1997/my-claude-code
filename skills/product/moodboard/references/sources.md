# Sources

This file covers where to look, how to reach each site and how to get an image out of it. Treat the site list as a starting point. Every board also runs open web searches for the problem, because blogs, case studies, pattern libraries and roundup posts often collect better examples than any one gallery.

## Free before paid

Search free sources first. Sites marked paid below need a paid plan for basic searching, so they go last. Use one only if the user says they have an account or the free sources come up short, and only once the user is logged in to it in Chrome. Don't build the plan around a paid site, and never ask the user to sign up.

## Reaching a site

- MCP. If the tool list has an MCP server for the site, use it. It returns structured results and real images.
- Browser. Load the `claude-in-chrome` tools in one ToolSearch call: `tabs_context_mcp`, `tabs_create_mcp`, `navigate`, `get_page_text`, `javascript_tool` and `computer`. Open a new tab and go to the site's own search URL. Read the result links and image URLs with `javascript_tool` instead of clicking through.
- Web search. Use `WebSearch` for open searches, and for `site:` searches on sites whose own search is poor. Open good results in the browser to get the images.
- Fetch or curl. Only for sites that serve plain HTML and images.

## Getting the image

Try these in order:

1. The page's own image. On a shot, screen or article page, read `meta[property="og:image"]` or the right `img` with `javascript_tool`, then run `curl -L -o img/<site>-<n>.<ext> "<url>"`. Image CDNs usually serve files even when the page blocks fetching. When an article shows several examples, take the image of the one you're keeping, not the article's header image.
2. A screenshot of the live site. For galleries that link to real websites, and for public product pages, take one with headless Chrome:
   ```
   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --hide-scrollbars \
     --window-size=1440,900 --screenshot=img/<site>-<n>.png "<url>"
   ```
   The site may have changed since the gallery featured it. Credit both the gallery and the site.
3. If neither works for a candidate, drop it and take the next one. Every kept card has an image.

## Open web search

Run two or three plain searches for the problem itself, next to the site searches. Word them the way people write about the problem:

- `<screen> UI examples` or `best <screen> designs <year>` finds roundup posts that collect real products' screens.
- `<screen> UX case study` or `redesigning <screen>` finds case studies with before and after screens and the reasoning behind them.
- `<screen> design pattern` or `<screen> best practices` finds pattern libraries and UX articles, which also show what to avoid.
- `<product type> <screen>`, such as "treasury app login", finds real products in the user's space.

These searches tend to turn up UX Collective and other Medium publications, Smashing Magazine, Nielsen Norman Group articles, growth.design case studies, designers' portfolio case studies, and public design system docs like Material, Polaris, Atlassian, Carbon and GOV.UK, whose pattern pages show a problem solved and explain why. On the card, credit the original product or designer and link the article as the source.

Skip SEO listicles that embed other people's Dribbble shots without credit. Go to the original shot.

## Sites

| Site | Cost | Reach | Good for | Query tips |
|---|---|---|---|---|
| Dribbble, dribbble.com | free | Browser, blocks plain fetch | Visual direction, polish, colour and type ideas. Mostly concept work, not shipped. | `dribbble.com/search/<terms>` with short terms like "login dark" or "analytics dashboard". Treat results as mood, not as proof a pattern works. |
| Behance, behance.net | free | Browser, blocks plain fetch | Full case studies with many screens and the designer's reasoning. | Search "<product type> UI". One project can give several cards, but count it once per section. |
| 21st.dev | free | Browser or fetch | React and Tailwind components, often built on shadcn, that the user can install. | Search by component, like "pricing table" or "sign in". Link the component page so the user can copy it. |
| Collect UI, collectui.com | free | Fetch or browser | Dribbble shots grouped by Daily UI category. Quick for common screens. | Browse the category at `collectui.com/challenges/<name>`. |
| Design system docs: Material, Polaris, Atlassian, Carbon, GOV.UK | free | Fetch or browser | Shipped patterns with usage guidance for forms, empty states, tables and errors. | Search the docs for the pattern. Screenshot the example, not the prose. |
| Product sites and public apps | free | Browser, headless screenshot | Competitors' and peers' public screens, like login, pricing and docs pages. | Find them with a web search for "<product type> app". Public pages only, never pages behind the user's own accounts. |
| Awwwards, awwwards.com | free | Browser | Ambitious marketing sites, motion and typography. | For landing and marketing problems. Rarely useful for app UI. |
| Land-book, land-book.com | free | Browser | Landing pages filtered by industry and style. | Filter by category, such as SaaS or fintech, and screenshot the live site. |
| Godly, godly.website | free | Browser | A curated set of highly polished web design. | Good for brand-heavy landing pages. |
| SaaS Landing Page, saaslandingpage.com | free | Fetch or browser | SaaS landing page sections grouped by type, such as pricing, hero and testimonials. | Pick the section type that matches the problem. |
| Lapa Ninja, lapa.ninja | free | Fetch or browser | Landing pages by category. | An alternative to Land-book. |
| Mobbin, mobbin.com | paid | MCP or browser, logged in | Shipped app screens and flows for iOS, Android and web. | Only with an account. Search by screen type, then filter by platform. |
| Refero, refero.design | paid | Browser, logged in | Shipped web app screens, searchable by pattern. | Only with an account. |
| Page Flows, pageflows.com | paid | Browser, logged in | Recordings of whole flows. | Only with an account, and only when the problem is a sequence of screens. |

Free tiers and prices change. If a site listed as free now puts search behind a paywall, treat it as paid and note that in `brief.md`.

## Choosing sources

- For a screen inside an app, start with web searches for case studies and real products, then design system docs for the pattern, then Dribbble, Behance or 21st.dev for visual polish.
- For landing and marketing pages, use Land-book, Godly, SaaS Landing Page and Awwwards, plus real competitor sites.
- For a single component like a table or a picker, start with 21st.dev and design system docs.
- For native mobile, search Dribbble and Behance with "iOS" or "Android" in the terms, look for app case studies on the web, and read Apple's and Google's design guidelines. Skip desktop web galleries.

Mix shipped work with concepts, and mark each card as one or the other. A concept shot shows a mood. A shipped screen shows the pattern works for real users.
