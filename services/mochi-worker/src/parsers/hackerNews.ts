export interface HackerNewsParseInput {
  url: string;
  html: string;
}

export interface HackerNewsStory {
  hnId: string;
  rank: number;
  title: string;
  url: string;
  points: number;
  author: string;
  comments: number;
}

export interface HackerNewsFrontPageOutput {
  source: "hacker-news";
  url: string;
  timestamp: string;
  htmlLength: number;
  stories: HackerNewsStory[];
}

export function parseHackerNewsFrontPage(input: HackerNewsParseInput): HackerNewsFrontPageOutput {
  const stories: HackerNewsStory[] = [];
  const storyPattern = /<tr[^>]*class=['"][^'"]*\bathing\b[^'"]*['"][^>]*id=['"]([^'"]+)['"][^>]*>([\s\S]*?)<\/tr>\s*<tr[^>]*>([\s\S]*?)<\/tr>/gi;

  for (const match of input.html.matchAll(storyPattern)) {
    const hnId = match[1];
    const storyRow = match[2];
    const subtextRow = match[3];
    const titleAnchor = storyRow.match(/<span[^>]*class=['"]titleline['"][^>]*>\s*<a[^>]*href=['"]([^'"]+)['"][^>]*>([\s\S]*?)<\/a>/i);
    if (!titleAnchor) {
      continue;
    }

    stories.push({
      hnId,
      rank: parseFirstInt(storyRow.match(/<span[^>]*class=['"]rank['"][^>]*>(.*?)<\/span>/i)?.[1] ?? ""),
      title: cleanText(titleAnchor[2]),
      url: normalizeURL(titleAnchor[1], input.url),
      points: parseFirstInt(subtextRow.match(/<span[^>]*class=['"]score['"][^>]*>(.*?)<\/span>/i)?.[1] ?? ""),
      author: cleanText(subtextRow.match(/<a[^>]*class=['"]hnuser['"][^>]*>(.*?)<\/a>/i)?.[1] ?? ""),
      comments: parseComments(subtextRow),
    });
  }

  return {
    source: "hacker-news",
    url: input.url,
    timestamp: new Date().toISOString(),
    htmlLength: input.html.length,
    stories,
  };
}

function parseComments(html: string): number {
  const links = [...html.matchAll(/<a[^>]*href=['"]item\?id=[^'"]+['"][^>]*>(.*?)<\/a>/gi)].map((match) => cleanText(match[1]));
  const commentsLink = links.find((text) => text.includes("comment"));
  if (!commentsLink || commentsLink === "discuss") {
    return 0;
  }
  return parseFirstInt(commentsLink);
}

function parseFirstInt(value: string): number {
  const match = value.match(/\d+/);
  return match ? Number.parseInt(match[0], 10) : 0;
}

function normalizeURL(href: string, baseURL: string): string {
  return new URL(decodeEntities(href), baseURL).toString();
}

function cleanText(value: string): string {
  return decodeEntities(value.replace(/<[^>]+>/g, "").replace(/\s+/g, " ").trim());
}

function decodeEntities(value: string): string {
  return value
    .replaceAll("&amp;", "&")
    .replaceAll("&lt;", "<")
    .replaceAll("&gt;", ">")
    .replaceAll("&quot;", "\"")
    .replaceAll("&#39;", "'")
    .replaceAll("&#x27;", "'");
}
