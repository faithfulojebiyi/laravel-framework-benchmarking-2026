import { clusterShare } from 'bunavel';
import type { SqlOptions } from 'bunavel/sql';

export interface AppConfig {
  env: string;
  debug: boolean;
  url: string;
  port: number;
  /** Requests must be for APP_URL's host; off in `local` and `testing`. */
  trustHosts: boolean;
  database: SqlOptions;
}

export const DATA_LAYERS = ['sql', 'drizzle'] as const;
export type DataLayer = (typeof DATA_LAYERS)[number];

/** CHIRPER_DATA: the hand-written SQL (`sql`, the default) or Drizzle (`drizzle`). */
export function dataLayer(env: NodeJS.ProcessEnv = process.env): DataLayer {
  const raw = env.CHIRPER_DATA;

  if (raw === undefined || raw === '') return 'sql';

  if (!(DATA_LAYERS as readonly string[]).includes(raw))
    throw new Error(`CHIRPER_DATA must be one of ${DATA_LAYERS.join(', ')}`);

  return raw as DataLayer;
}

/** Pool size when DB_MAX_CONNECTIONS is unset. */
export const DEFAULT_MAX_CONNECTIONS = 10;

export function positiveInt(name: string, raw: string | undefined, fallback: number): number {
  if (raw === undefined || raw === '') return fallback;

  const value = Number(raw);

  if (!Number.isInteger(value) || value < 1) throw new Error(`${name} must be an integer >= 1`);

  return value;
}

/**
 * This process's pool size. DB_MAX_CONNECTIONS is the budget of the whole app: with
 * WEB_CONCURRENCY=N the N processes split it, so together they open no more connections than one
 * process would.
 */
export function maxConnections(env: NodeJS.ProcessEnv = process.env): number {
  return clusterShare(
    positiveInt('DB_MAX_CONNECTIONS', env.DB_MAX_CONNECTIONS, DEFAULT_MAX_CONNECTIONS),
  );
}

const SSL_MODES = ['disable', 'prefer', 'require', 'verify-ca', 'verify-full'] as const;
type SslMode = (typeof SSL_MODES)[number];
/** URL parameters Bun.SQL reads as the TLS mode of a MySQL connection. */
const URL_SSL_PARAMS = ['sslmode', 'ssl-mode', 'ssl', 'tls'];

/**
 * The TLS mode: DB_SSL_MODE when set; else none when DATABASE_URL names its own (Bun reads it
 * from the URL, and an option would override it); else `prefer`. Laravel Cloud injects a
 * `mysql://` DATABASE_URL and encrypts traffic up to its database proxy, so `prefer` uses TLS
 * when the server offers it and plain TCP otherwise.
 */
function sslMode(env: NodeJS.ProcessEnv): SslMode | undefined {
  const raw = env.DB_SSL_MODE;

  if (raw) {
    if (!(SSL_MODES as readonly string[]).includes(raw))
      throw new Error(`DB_SSL_MODE must be one of ${SSL_MODES.join(', ')}`);

    return raw as SslMode;
  }

  if (env.DATABASE_URL) {
    const params = new URL(env.DATABASE_URL).searchParams;

    if (URL_SSL_PARAMS.some((p) => params.has(p))) return undefined;
  }

  return 'prefer';
}

/**
 * The database connection: DATABASE_URL when set, else the DB_* variables. MySQL 8 accounts use
 * caching_sha2_password, which over plain TCP needs the server's RSA key, so a connection that
 * falls back to plain TCP may fetch it.
 */
function database(env: NodeJS.ProcessEnv): SqlOptions {
  const max = maxConnections(env);
  const tls = sslMode(env);
  const common = { max, allowPublicKeyRetrieval: true, ...(tls && { tls }) } as const;

  if (env.DATABASE_URL) return { url: env.DATABASE_URL, ...common };

  return {
    adapter: 'mysql',
    hostname: env.DB_HOST ?? '127.0.0.1',
    port: positiveInt('DB_PORT', env.DB_PORT, 3306),
    database: env.DB_DATABASE ?? 'chirper',
    username: env.DB_USERNAME ?? 'root',
    password: env.DB_PASSWORD ?? '',
    ...common,
  };
}

export function loadConfig(env: NodeJS.ProcessEnv = process.env): AppConfig {
  const appEnv = env.APP_ENV ?? 'production';
  const port = positiveInt('PORT', env.PORT, 8000);

  return {
    env: appEnv,
    debug: env.APP_DEBUG === 'true',
    url: env.APP_URL ?? `http://localhost:${port}`,
    port,
    trustHosts: appEnv !== 'local' && appEnv !== 'testing',
    database: database(env),
  };
}
