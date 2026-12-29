import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { forkJoin } from 'rxjs';

import { EventList } from './components/event-list';
import { SummaryCards } from './components/summary-cards';
import { ToolTable } from './components/tool-table';
import { Summary, Tool, UsageEvent } from './models';
import { UsageService } from './usage.service';

type State = 'idle' | 'loading' | 'error' | 'empty' | 'ready';

@Component({
  selector: 'app-root',
  imports: [FormsModule, SummaryCards, ToolTable, EventList],
  templateUrl: './app.html',
})
export class App {
  private readonly usage = inject(UsageService);

  developerId = '';
  month = new Date().toISOString().slice(0, 7);

  readonly state = signal<State>('idle');
  readonly summary = signal<Summary | null>(null);
  readonly events = signal<UsageEvent[]>([]);

  // Ferramenta clicada na tabela, usada para filtrar os eventos recentes.
  readonly selected = signal<Tool | null>(null);
  readonly visibleEvents = computed(() => {
    const tool = this.selected();
    return tool ? this.events().filter((event) => event.tool === tool) : this.events();
  });

  toggle(tool: Tool): void {
    this.selected.update((current) => (current === tool ? null : tool));
  }

  search(): void {
    const developerId = this.developerId.trim();
    if (!developerId || !this.month) {
      return;
    }

    this.selected.set(null);
    this.state.set('loading');
    forkJoin({
      summary: this.usage.getSummary(developerId, this.month),
      events: this.usage.getRecentEvents(developerId),
    }).subscribe({
      next: ({ summary, events }) => {
        this.summary.set(summary);
        this.events.set(events);
        this.state.set('ready');
      },
      error: (error: HttpErrorResponse) => {
        this.state.set(error.status === 404 ? 'empty' : 'error');
      },
    });
  }
}
