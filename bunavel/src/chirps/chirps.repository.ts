export interface AuthorRow {
  id: number;
  username: string;
  created_at: Date | null;
  updated_at: Date | null;
}

export interface ChirpRow {
  id: number;
  text: string;
  author_id: number;
  created_at: Date | null;
  updated_at: Date | null;
}

/**
 * The chirper's data layer. The app picks one implementation at boot with CHIRPER_DATA: the
 * hand-written SQL (`SqlChirpsRepository`, the default) or Drizzle (`DrizzleChirpsRepository`).
 */
export abstract class ChirpsRepository {
  abstract count(): Promise<number>;

  /** One page, newest first. */
  abstract page(limit: number, offset: number): Promise<ChirpRow[]>;

  abstract find(id: number): Promise<ChirpRow | undefined>;

  /** The authors of some chirps, in one query. */
  abstract authors(ids: number[]): Promise<AuthorRow[]>;
}
