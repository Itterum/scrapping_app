import type { Config } from "../config";
import { FetchBrowserRunner } from "./fetchRunner";
import { MockBrowserRunner } from "./mockRunner";
import type { BrowserRunner } from "./runner";

export function createBrowserRunner(config: Config): BrowserRunner {
  if (config.browserRunner === "mock") {
    return new MockBrowserRunner();
  }
  return new FetchBrowserRunner();
}
