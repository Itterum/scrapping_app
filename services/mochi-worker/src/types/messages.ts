export interface ParseJob {
  jobId: string;
  runId: string;
  sourceId: string;
  url: string;
  jobType: string;
  parserScript: string;
  profileId: string;
  proxyId: string | null;
  attempt: number;
  maxAttempts: number;
  createdAt: string;
}

export interface ParseResult {
  jobId: string;
  runId: string;
  sourceId: string;
  url: string;
  status: "success";
  data: {
    url: string;
    title: string;
    timestamp: string;
    htmlLength: number;
  };
  finishedAt: string;
}

export interface ParseError {
  jobId: string;
  runId: string;
  sourceId: string;
  url: string;
  errorType: "temporary" | "permanent";
  message: string;
  attempt: number;
  maxAttempts: number;
  occurredAt: string;
}
