import { loadConfig } from "./config";
import { createBrowserRunner } from "./browser";
import { createKafkaClients, publishDead, publishError, publishResult } from "./kafka/client";
import { PermanentParseError } from "./parsers/registry";
import type { ParseError, ParseJob } from "./types/messages";

const config = loadConfig();
const runner = createBrowserRunner(config);
const { consumer, producer } = await createKafkaClients(config);

console.log(JSON.stringify({ level: "info", service: config.serviceName, msg: "worker started" }));

await consumer.run({
  eachMessage: async ({ message }) => {
    const raw = message.value?.toString();
    if (!raw) {
      return;
    }
    let job: ParseJob;
    try {
      job = JSON.parse(raw) as ParseJob;
      validateJob(job);
    } catch (error) {
      console.error(JSON.stringify({ level: "error", msg: "invalid parse job", error: formatError(error) }));
      return;
    }

    try {
      const result = await runner.run(job);
      await publishResult(producer, result);
      console.log(JSON.stringify({ level: "info", msg: "job processed", jobId: job.jobId, runId: job.runId, sourceId: job.sourceId, url: job.url, attempt: job.attempt }));
    } catch (error) {
      const parseError = toParseError(job, error);
      if (parseError.errorType === "permanent" || job.attempt >= job.maxAttempts) {
        await publishDead(producer, parseError);
      } else {
        await publishError(producer, parseError);
      }
      console.error(JSON.stringify({ level: "error", msg: "job failed", ...parseError }));
    }
  },
});

function validateJob(job: ParseJob): void {
  const required: Array<keyof ParseJob> = ["jobId", "runId", "sourceId", "url", "parserScript", "createdAt"];
  for (const key of required) {
    if (!job[key]) {
      throw new Error(`${key} is required`);
    }
  }
  if (!job.attempt || !job.maxAttempts) {
    throw new Error("attempt and maxAttempts are required");
  }
}

function toParseError(job: ParseJob, error: unknown): ParseError {
  const permanent = error instanceof PermanentParseError;
  return {
    jobId: job.jobId,
    runId: job.runId,
    sourceId: job.sourceId,
    url: job.url,
    errorType: permanent ? "permanent" : "temporary",
    message: formatError(error),
    attempt: job.attempt,
    maxAttempts: job.maxAttempts,
    occurredAt: new Date().toISOString(),
  };
}

function formatError(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }
  return String(error);
}
