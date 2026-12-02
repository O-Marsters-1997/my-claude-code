# Sources

Where to look, how to reach each site, and how to get an image out of it. This is not a closed list: if a better source fits the brief, use it and note how you reached it in `brief.md`.

## Reaching a site

- **MCP**: if a site's MCP server is connected (check the tool list, e.g. a Mobbin server), prefer it. It returns structured results and real screen images.
- **Browser**: the `claude-in-chrome` tools. Load them in one ToolSearch call (`tabs_context_mcp`, `tabs_create_mcp`, `navigate`, `get_page_text`, `javascript_tool`, `computer`). Open a new tab, use the site's own search URL, then read result links and image URLs with `javascript_tool` rather than clicking through.
- **Web search**: `site:dribbble.com/shots fintech login` finds candidates on sites with poor search, but still open them in the browser to get the image.
- **Fetch / curl**: only for sites that serve plain HTML and images.

## Getting the image

In order of preference:

1. **The site's own image**: on a shot or screen page, read `meta[property="og:image"]` or the largest `img` with `javascript_tool`, then `curl -L -o img/<site>-<n>.<ext> "<url>"`. Image CDNs are fetchable even where the page isn't.
2. **A live-site screenshot**: for gallery sites that link to real websites (Awwwards, Land-book, Godly), screenshot the live page with headless Chrome:
   ```
   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --hide-scrollbars \
     --window-size=1440,900 --screenshot=img/<site>-<n>.png "<url>"
   ```
   The live site may have changed since it was featured; credit the gallery and the site.
3. If neither works for one candidate, drop it and take the next. Every kept card has an image.

## Sites

| Site | Reach | Good for | Query tips |
|---|---|---|---|
| **Mobbin** (mobbin.com) | MCP if connected, else browser (needs the user's login) | Real shipped app screens and flows, iOS/Android/web. The best source for "how do real apps do X". | Search by screen type ("login", "paywall", "settings") then filter platform. Flows show the steps around a screen. |
| **Page Flows** (pageflows.com) | Browser (login) | Recorded end-to-end flows: onboarding, checkout, cancellation. | Search by flow name; good when the problem is a sequence, not a screen. |
| **Dribbble** (dribbble.com) | Browser; blocks plain fetch | Visual direction, polish, colour and type ideas. Often concept work, not shipped. | `dribbble.com/search/<terms>`. Short terms: "login dark", "analytics dashboard". Treat as mood, not as proof a pattern works. |
| **Behance** (behance.net) | Browser; blocks plain fetch | Full case studies with many screens and a design rationale. | Search "<product type> UI"; one project can yield several cards, but credit and count it once per section. |
| **21st.dev** | Browser or fetch | Real React/Tailwind components (often shadcn-based) the user can install. Great for developers. | Search by component ("pricing table", "sign in"). Link the component page so the user can copy it. |
| **Collect UI** (collectui.com) | Fetch or browser | Dribbble shots grouped by Daily UI challenge category. Fast for common screens. | Browse the category (`collectui.com/challenges/<name>`). |
| **Awwwards** (awwwards.com) | Browser | Ambitious marketing sites, motion, typography. | Use for landing and marketing problems; rarely for app UI. |
| **Land-book** (land-book.com) | Browser | Landing pages filtered by industry and style. | Filter by category (SaaS, fintech); screenshot the live site. |
| **Godly** (godly.website) | Browser | Curated, very polished web design. | Good for brand-heavy landing pages. |
| **SaaS Landing Page** (saaslandingpage.com) | Fetch or browser | SaaS landing sections grouped by type (pricing, hero, testimonials). | Pick the section type that matches the problem. |
| **Refero** (refero.design) | Browser (login) | Shipped web app screens, searchable by pattern. | Similar to Mobbin for web; search by UI element. |
| **Lapa Ninja** (lapa.ninja) | Fetch or browser | Landing pages by category. | Alternative to Land-book. |

## Choosing sites

- Product UI problems (a screen inside an app): Mobbin, Refero, Page Flows first for proof, Dribbble or 21st.dev for polish.
- Landing and marketing pages: Land-book, Godly, SaaS Landing Page, Awwwards.
- Component-level problems (a table, a picker): 21st.dev first, then Mobbin.
- Native mobile: Mobbin with the iOS or Android filter; skip web galleries.

Mix shipped work with concept work and say which is which in the card's source line: a concept shot is a mood, a shipped screen is evidence the pattern survives real users.
