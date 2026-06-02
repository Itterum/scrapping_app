import { getParser } from "../parsers/registry";
import type { BrowserRunner } from "./runner";
import type { ParseJob, ParseResult } from "../types/messages";

export class MockBrowserRunner implements BrowserRunner {
  async run(job: ParseJob): Promise<ParseResult> {
    const parser = getParser(job.parserScript);
    const html = "<!doctype html><html><head><title>Example Domain</title></head><body></body></html>";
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
