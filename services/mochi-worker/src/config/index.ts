export interface Config {
  serviceName: string;
  kafkaBrokers: string[];
  browserRunner: "fetch" | "mock";
}

export function loadConfig(): Config {
  const runner = process.env.BROWSER_RUNNER === "mock" ? "mock" : "fetch";
  return {
    serviceName: process.env.SERVICE_NAME ?? "mochi-worker",
    kafkaBrokers: splitCSV(process.env.KAFKA_BROKERS ?? "localhost:9092"),
    browserRunner: runner,
  };
}

function splitCSV(value: string): string[] {
  return value
    .split(",")
    .map((part) => part.trim())
    .filter((part) => part.length > 0);
}
