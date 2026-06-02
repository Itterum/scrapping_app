export interface ArtifactStorage {
  putHTML(jobId: string, html: string): Promise<string>;
}

export class NoopArtifactStorage implements ArtifactStorage {
  async putHTML(jobId: string, _html: string): Promise<string> {
    return `noop://${jobId}`;
  }
}
