import { getParser } from "../parsers/registry";
import type { BrowserRunner } from "./runner";
import type { ParseJob, ParseResult } from "../types/messages";

export class FetchBrowserRunner implements BrowserRunner {
  async run(job: ParseJob): Promise<ParseResult> {
    const response = await fetch(job.url, {
      headers: {
        "user-agent": "scraper-platform-mvp/0.1",
      },
    });
    if (!response.ok) {
      throw new Error(`fetch failed with status ${response.status}`);
    }
    const html = await response.text();
    const parser = getParser(job.parserScript);
    return {
      jobId: job.jobId,
      runId: job.runId,
      sourceId: job.sourceId,
      url: job.url,
      status: "success",
      data: parser({ url: job.url, html }),
      finishedAt: new Date().toISOString(),
    };
  }
}
