import type { DynamicModule } from 'bunavel';
import { DrizzleModule } from 'bunavel/drizzle';
import { drizzle } from 'drizzle-orm/bun-sql/mysql';
import { ChirpsRepository } from './chirps.repository';
import { DrizzleChirpsRepository } from './drizzle-chirps.repository';

/**
 * The Drizzle data layer's part of ChirpsModule. Loaded with `import()` only when
 * CHIRPER_DATA=drizzle, so the default build never evaluates Drizzle. Drizzle shares SqlModule's
 * pool (`sql: true`): both layers run on the same Bun.SQL connections and DB_MAX_CONNECTIONS.
 */
export function drizzleChirpsLayer(): Pick<DynamicModule, 'imports' | 'providers'> {
  return {
    imports: [DrizzleModule.forRoot({ sql: true, drizzle })],
    providers: [{ provide: ChirpsRepository, useClass: DrizzleChirpsRepository }],
  };
}
