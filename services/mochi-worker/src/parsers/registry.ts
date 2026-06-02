import { parseDemo } from "./demo";
import { parseHackerNewsFrontPage } from "./hackerNews";

export const parsers = {
  demo_parser: parseDemo,
  hacker_news_front_page: parseHackerNewsFrontPage,
};

export type ParserName = keyof typeof parsers;

export function getParser(name: string) {
  if (name in parsers) {
    return parsers[name as ParserName];
  }
  throw new PermanentParseError(`parser script ${name} is not registered`);
}

export class PermanentParseError extends Error {
  readonly errorType = "permanent" as const;
}
