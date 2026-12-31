import { Component, DestroyRef, OnInit, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { sampleOpportunities } from './overview/sample-opportunities';
interface Conversation {
  id: number;
  title: string;
  messages: { role: string; text: string }[];
}
@Component({ selector: 'app-chat', imports: [FormsModule], templateUrl: './chat.html' })
export class Chat implements OnInit {
  private http = inject(HttpClient);
  private destroyRef = inject(DestroyRef);
  sending = signal(false);
  error = signal('');
  loading = signal(true);
  loadFailed = signal(false);
  includeInstagram = false;
  route = inject(ActivatedRoute);
  opportunity = sampleOpportunities.find(
    (item) => item.id === this.route.snapshot.queryParamMap.get('opportunity'),
  );
  private auditPrompt = inject(Router).getCurrentNavigation()?.extras.state?.['auditPrompt'];
  input = typeof this.auditPrompt === 'string' ? this.auditPrompt : this.opportunity
    ? `SAMPLE OPPORTUNITY — fictional content\n\n${this.opportunity.title}\n\nContext\n${this.opportunity.context}\n\nPrompt\n${this.opportunity.prompt}`
    : this.route.snapshot.queryParamMap.get('idea') || '';
  conversations: Conversation[] = [{ id: -1, title: 'New conversation', messages: [] }];
  active = -1;
  nextId = -2;
  ngOnInit() {
    this.loadConversations();
  }
  loadConversations() {
    this.loading.set(true);
    this.error.set('');
    this.http
      .get<Conversation[]>('/api/conversations')
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (saved) => {
          const blank: Conversation = {
            id: this.nextId--,
            title: 'New conversation',
            messages: [],
          };
          this.conversations = saved.length && !this.input ? saved : [blank, ...saved];
          this.active = this.conversations[0].id;
          this.loadFailed.set(false);
          this.loading.set(false);
        },
        error: () => {
          this.error.set('Could not load your conversations. Retry before sending a message.');
          this.loadFailed.set(true);
          this.loading.set(false);
        },
      });
  }
  get current() {
    return this.conversations.find((c) => c.id === this.active)!;
  }
  newChat() {
    if (this.sending() || this.loading() || this.loadFailed()) return;
    this.error.set('');
    const id = this.nextId--;
    this.conversations.push({ id, title: 'New conversation', messages: [] });
    this.active = id;
    this.input = '';
  }
  deleteChat(id: number) {
    if (this.sending() || this.loading() || this.loadFailed()) return;
    this.error.set('');
    const remove = () => {
      this.conversations = this.conversations.filter((c) => c.id !== id);
      if (!this.conversations.length) this.newChat();
      else if (this.active === id) this.active = this.conversations[0].id;
    };
    if (id < 0) {
      remove();
      return;
    }
    this.sending.set(true);
    this.http
      .delete(`/api/conversations/${id}`)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.sending.set(false);
          remove();
        },
        error: () => {
          this.error.set('Could not delete this conversation. Please try again.');
          this.sending.set(false);
        },
      });
  }
  send() {
    const text = this.input.trim();
    if (!text || this.sending() || this.loading() || this.loadFailed()) return;
    const conversation = this.current;
    conversation.messages.push({ role: 'user', text });
    this.error.set('');
    this.sending.set(true);
    this.http
      .post<{ reply: string; conversation_id: number; title: string }>('/api/chat', {
        message: text,
        conversation_id: conversation.id > 0 ? conversation.id : 0,
        include_instagram: this.includeInstagram,
      })
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (response) => {
          const previousId = conversation.id;
          conversation.id = response.conversation_id;
          if (this.active === previousId) this.active = conversation.id;
          conversation.messages.push({ role: 'assistant', text: response.reply });
          conversation.title = response.title;
          this.input = '';
          this.sending.set(false);
        },
        error: (error) => {
          conversation.messages.pop();
          this.error.set(
            error.status === 401
              ? 'Please sign in again to use Chat. Your message is still here.'
              : error.status === 400
                ? 'This message or conversation is too long. Shorten your message or start a new conversation.'
                : (error.status === 502 || error.status === 409 || error.status === 404) &&
                    typeof error.error === 'string'
                  ? error.error.trim()
                  : 'Could not get a reply. Your message is still here—try again.',
          );
          this.sending.set(false);
        },
      });
  }
}
