import { Module, type DynamicModule } from 'bunavel';
import type { DataLayer } from '../config';
import { ChirpsController } from './chirps.controller';
import { ChirpsRepository } from './chirps.repository';
import { ChirpsService } from './chirps.service';
import { SqlChirpsRepository } from './sql-chirps.repository';

@Module({
  controllers: [ChirpsController],
  providers: [ChirpsService],
})
export class ChirpsModule {
  /** The chirps feature on one data layer. The container awaits the promise at boot. */
  static async register(data: DataLayer): Promise<DynamicModule> {
    if (data === 'drizzle') {
      const { drizzleChirpsLayer } = await import('./drizzle-chirps.layer');

      return { module: ChirpsModule, ...drizzleChirpsLayer() };
    }

    return {
      module: ChirpsModule,
      providers: [{ provide: ChirpsRepository, useClass: SqlChirpsRepository }],
    };
  }
}
