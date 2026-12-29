import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { Summary, UsageEvent } from './models';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  getSummary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(`${this.url(developerId)}/summary`, { params: { month } });
  }

  getRecentEvents(developerId: string, limit = 20): Observable<UsageEvent[]> {
    return this.http
      .get<{ items: UsageEvent[] }>(`${this.url(developerId)}/events`, { params: { limit } })
      .pipe(map((response) => response.items));
  }

  // "/api" é repassado para a API pelo Nginx (ou pelo proxy do ng serve).
  private url(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}
