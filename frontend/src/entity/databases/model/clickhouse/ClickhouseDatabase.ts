import type { ClickhouseVersion } from './ClickhouseVersion';

export interface ClickhouseDatabase {
  id: string;
  version: ClickhouseVersion;

  // connection data
  host: string;
  port: number;
  username: string;
  password: string;
  database?: string;
  isSecure: boolean;
}
