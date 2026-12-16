import { bigint, datetime, mysqlTable, varchar } from 'drizzle-orm/mysql-core';

/*
 * The Drizzle tables for the drizzle data layer (CHIRPER_DATA=drizzle), matching the migrations in
 * migrations.ts. Keys are the column names, so rows have the same shape as the hand-written SQL's.
 */

export const authors = mysqlTable('authors', {
  id: bigint('id', { mode: 'number', unsigned: true }).autoincrement().primaryKey(),
  username: varchar('username', { length: 255 }).notNull(),
  created_at: datetime('created_at', { mode: 'date', fsp: 6 }),
  updated_at: datetime('updated_at', { mode: 'date', fsp: 6 }),
});

export const chirps = mysqlTable('chirps', {
  id: bigint('id', { mode: 'number', unsigned: true }).autoincrement().primaryKey(),
  text: varchar('text', { length: 255 }).notNull(),
  author_id: bigint('author_id', { mode: 'number', unsigned: true })
    .notNull()
    .references(() => authors.id),
  created_at: datetime('created_at', { mode: 'date', fsp: 6 }),
  updated_at: datetime('updated_at', { mode: 'date', fsp: 6 }),
});
