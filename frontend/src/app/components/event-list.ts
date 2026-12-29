import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { UNITS, UsageEvent } from '../models';

@Component({
  selector: 'app-event-list',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  template: `
    <table>
      <thead>
        <tr>
          <th>Data (UTC)</th>
          <th>Ferramenta</th>
          <th>Quantidade</th>
          <th>Custo</th>
        </tr>
      </thead>
      <tbody>
        @for (event of events(); track event.event_id) {
          <tr>
            <td>{{ event.timestamp | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</td>
            <td class="tool">{{ event.tool }}</td>
            <td>{{ event.quantity | number }} {{ units[event.tool] }}</td>
            <td>{{ event.cost_usd | currency: 'USD' }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
})
export class EventList {
  readonly events = input.required<UsageEvent[]>();
  readonly units = UNITS;
}
