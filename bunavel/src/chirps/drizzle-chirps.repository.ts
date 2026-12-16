import { Injectable } from 'bunavel';
import { InjectDrizzle } from 'bunavel/drizzle';
import { count, desc, eq, inArray } from 'drizzle-orm';
import type { BunMySqlDatabase } from 'drizzle-orm/bun-sql/mysql';
import { authors, chirps } from '../database/schema';
import { ChirpsRepository, type AuthorRow, type ChirpRow } from './chirps.repository';

/**
 * The chirper queries through Drizzle's query builder, on the same Bun.SQL pool. The authors are
 * eager-loaded with one `where id in (...)`, so a feed page is 3 queries and a chirp 2, as with
 * the hand-written SQL. Every query with parameters is a prepared statement on its connection.
 */
@Injectable()
export class DrizzleChirpsRepository extends ChirpsRepository {
  @InjectDrizzle() private readonly db!: BunMySqlDatabase;

  async count(): Promise<number> {
    const [row] = await this.db.select({ aggregate: count() }).from(chirps);

    return row?.aggregate ?? 0;
  }

  page(limit: number, offset: number): Promise<ChirpRow[]> {
    return this.db.select().from(chirps).orderBy(desc(chirps.id)).limit(limit).offset(offset);
  }

  async find(id: number): Promise<ChirpRow | undefined> {
    const [row] = await this.db.select().from(chirps).where(eq(chirps.id, id)).limit(1);

    return row;
  }

  authors(ids: number[]): Promise<AuthorRow[]> {
    return this.db.select().from(authors).where(inArray(authors.id, ids));
  }
}
