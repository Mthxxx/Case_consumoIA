import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input, output } from '@angular/core';

import { Summary, Tool, UNITS } from '../models';

@Component({
  selector: 'app-tool-table',
  imports: [CurrencyPipe, DecimalPipe],
  template: `
    <table>
      <thead>
        <tr>
          <th>Ferramenta</th>
          <th>Quantidade</th>
          <th>Custo</th>
          <th>Eventos</th>
        </tr>
      </thead>
      <tbody>
        @for (row of rows(); track row.tool) {
          <tr (click)="picked.emit(row.tool)" [class.selected]="selected() === row.tool">
            <td class="tool">
              <button type="button" class="link" [attr.aria-pressed]="selected() === row.tool">
                {{ row.tool }}
              </button>
              <div class="bar" title="Participação no custo do mês">
                <span [style.width.%]="(row.cost_usd / (summary().total_cost_usd || 1)) * 100"></span>
              </div>
            </td>
            <td>{{ row.quantity | number }} {{ units[row.tool] }}</td>
            <td>{{ row.cost_usd | currency: 'USD' }}</td>
            <td>{{ row.events }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
})
export class ToolTable {
  readonly summary = input.required<Summary>();
  readonly selected = input<Tool | null>(null);
  readonly picked = output<Tool>();
  readonly units = UNITS;

  // Uma linha por ferramenta que teve consumo no mês.
  readonly rows = computed(() =>
    (Object.keys(UNITS) as Tool[]).flatMap((tool) => {
      const data = this.summary().by_tool[tool];
      return data ? [{ tool, ...data }] : [];
    }),
  );
}
