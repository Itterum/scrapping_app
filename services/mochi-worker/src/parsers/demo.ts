export interface DemoParseInput {
  url: string;
  html: string;
}

export interface DemoParseOutput {
  url: string;
  title: string;
  timestamp: string;
  htmlLength: number;
}

export function parseDemo(input: DemoParseInput): DemoParseOutput {
  return {
    url: input.url,
    title: extractTitle(input.html),
    timestamp: new Date().toISOString(),
    htmlLength: input.html.length,
  };
}

function extractTitle(html: string): string {
  const match = html.match(/<title[^>]*>(.*?)<\/title>/is);
  if (!match) {
    return "";
  }
  return decodeEntities(match[1].replace(/\s+/g, " ").trim());
}

function decodeEntities(value: string): string {
  return value
    .replaceAll("&amp;", "&")
    .replaceAll("&lt;", "<")
    .replaceAll("&gt;", ">")
    .replaceAll("&quot;", "\"")
    .replaceAll("&#39;", "'");
}
