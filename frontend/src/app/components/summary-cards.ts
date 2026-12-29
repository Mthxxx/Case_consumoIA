import { CurrencyPipe, DatePipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { Summary } from '../models';

@Component({
  selector: 'app-summary-cards',
  imports: [CurrencyPipe, DatePipe],
  template: `
    <div class="cards">
      <div class="card">
        <span>Custo total</span>
        <strong>{{ summary().total_cost_usd | currency: 'USD' }}</strong>
      </div>
      <div class="card">
        <span>Total de eventos</span>
        <strong>{{ summary().total_events }}</strong>
      </div>
      <div class="card">
        <span>Última atividade (UTC)</span>
        <strong>{{ (summary().last_activity | date: 'dd/MM/yyyy HH:mm' : 'UTC') ?? '-' }}</strong>
      </div>
    </div>
  `,
})
export class SummaryCards {
  readonly summary = input.required<Summary>();
}
