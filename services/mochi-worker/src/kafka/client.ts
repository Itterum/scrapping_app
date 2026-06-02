import { Kafka, logLevel, type Consumer, type Producer } from "kafkajs";
import type { Config } from "../config";
import type { ParseError, ParseResult } from "../types/messages";

export interface KafkaClients {
  consumer: Consumer;
  producer: Producer;
}

export async function createKafkaClients(config: Config): Promise<KafkaClients> {
  const kafka = new Kafka({
    clientId: config.serviceName,
    brokers: config.kafkaBrokers,
    logLevel: logLevel.INFO,
  });
  const consumer = kafka.consumer({ groupId: "mochi-workers" });
  const producer = kafka.producer();
  await consumer.connect();
  await producer.connect();
  await consumer.subscribe({ topic: "parse.jobs", fromBeginning: false });
  return { consumer, producer };
}

export async function publishResult(producer: Producer, result: ParseResult): Promise<void> {
  await producer.send({
    topic: "parse.results",
    messages: [{ key: result.jobId, value: JSON.stringify(result) }],
  });
}

export async function publishError(producer: Producer, error: ParseError): Promise<void> {
  await producer.send({
    topic: "parse.errors",
    messages: [{ key: error.jobId, value: JSON.stringify(error) }],
  });
}

export async function publishDead(producer: Producer, error: ParseError): Promise<void> {
  await producer.send({
    topic: "parse.dead",
    messages: [{ key: error.jobId, value: JSON.stringify(error) }],
  });
}
