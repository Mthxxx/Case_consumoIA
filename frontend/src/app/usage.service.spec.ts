import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { UsageEvent } from './models';
import { UsageService } from './usage.service';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('busca o resumo do mês informado', () => {
    service.getSummary('dev-123', '2026-12').subscribe();

    const request = http.expectOne('/api/developers/dev-123/summary?month=2026-12');
    expect(request.request.method).toBe('GET');
    request.flush({});
  });

  it('devolve apenas a lista de eventos', () => {
    const event: UsageEvent = {
      event_id: '1',
      tool: 'devin',
      quantity: 2,
      cost_usd: 4.5,
      timestamp: '2026-12-15T10:30:00Z',
    };
    let result: UsageEvent[] = [];

    service.getRecentEvents('dev-123').subscribe((events) => (result = events));
    http.expectOne('/api/developers/dev-123/events?limit=20').flush({ items: [event] });

    expect(result).toEqual([event]);
  });
});
