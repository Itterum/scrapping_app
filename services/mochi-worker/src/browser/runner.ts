import type { ParseJob, ParseResult } from "../types/messages";

export interface BrowserRunner {
  run(job: ParseJob): Promise<ParseResult>;
}
