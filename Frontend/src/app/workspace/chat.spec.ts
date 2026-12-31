import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ActivatedRoute, Router, convertToParamMap } from '@angular/router';
import { Chat } from './chat';

const saved = {
  id: 1,
  title: 'Sunscreen',
  messages: [
    { role: 'user', text: 'My topic is sunscreen' },
    { role: 'assistant', text: 'A sunscreen reply' },
  ],
};
const reply = (text: string, id = 1) => ({
  reply: text,
  conversation_id: id,
  title: 'Saved conversation',
});

describe('Saved Chat', () => {
  let http: HttpTestingController;
  afterEach(() => http.verify());
  async function createChat(
    params: Record<string, string> = {},
    conversations: (typeof saved)[] = [],
    auditPrompt = '',
  ) {
    await TestBed.configureTestingModule({
      imports: [Chat],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: Router, useValue: { getCurrentNavigation: () => ({ extras: { state: { auditPrompt: auditPrompt || undefined } } }) } },
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { queryParamMap: convertToParamMap(params) } },
        },
      ],
    }).compileComponents();
    const fixture = TestBed.createComponent(Chat);
    http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
    http.expectOne('/api/conversations').flush(conversations);
    await fixture.whenStable();
    return fixture;
  }

  it('prefills a sample without sending and saves its edited message after Send', async () => {
    const fixture = await createChat({ opportunity: 'revisit-routines' });
    const chat = fixture.componentInstance;
    expect(chat.input).toContain('SAMPLE OPPORTUNITY');
    expect(chat.current.messages).toEqual([]);
    const textarea: HTMLTextAreaElement = fixture.nativeElement.querySelector('textarea');
    textarea.value = 'My edited prompt';
    textarea.dispatchEvent(new Event('input'));
    fixture.nativeElement
      .querySelector('form')
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    const request = http.expectOne('/api/chat');
    expect(request.request.body).toEqual({
      message: 'My edited prompt',
      conversation_id: 0,
      include_instagram: false,
    });
    expect(chat.sending()).toBe(true);
    chat.send();
    http.expectNone('/api/chat');
    request.flush(reply('A real reply'));
    await fixture.whenStable();
    expect(chat.current.id).toBe(1);
    expect(chat.current.messages[1].text).toBe('A real reply');
    expect(fixture.nativeElement.textContent).toContain('A real reply');
    expect(chat.input).toBe('');
  });

  it('opens an audit in a new chat and sends only after the user edits and submits', async () => {
    const context = 'Profile audit: recommendation and supporting quote. My question: Help me apply this.';
    const fixture = await createChat({}, [structuredClone(saved)], context);
    const chat = fixture.componentInstance;
    expect(chat.input).toBe(context);
    expect(chat.current.id).toBeLessThan(0);
    expect(chat.current.messages).toEqual([]);
    http.expectNone('/api/chat');
    const textarea: HTMLTextAreaElement = fixture.nativeElement.querySelector('textarea');
    textarea.value = context + ' Focus on my biography.';
    textarea.dispatchEvent(new Event('input'));
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    const request = http.expectOne('/api/chat');
    expect(request.request.body.message).toBe(textarea.value);
    expect(request.request.body.conversation_id).toBe(0);
    expect(request.request.body.include_instagram).toBe(false);
    request.flush(reply('One practical change', 2));
    await fixture.whenStable();
  });

  it('reloads saved messages and requests follow-ups by saved conversation ID', async () => {
    const fixture = await createChat({}, [structuredClone(saved)]);
    const chat = fixture.componentInstance;
    expect(fixture.nativeElement.textContent).toContain('A sunscreen reply');
    chat.input = 'Suggest an opening';
    chat.send();
    const request = http.expectOne('/api/chat');
    expect(request.request.body).toEqual({
      message: 'Suggest an opening',
      conversation_id: 1,
      include_instagram: false,
    });
    expect(request.request.body.history).toBeUndefined();
    request.flush(reply('An opening'));
    await fixture.whenStable();
    expect(chat.current.messages).toHaveLength(4);
  });

  it('keeps a failed follow-up editable and retries without duplicating messages', async () => {
    const fixture = await createChat({}, [structuredClone(saved)]);
    const chat = fixture.componentInstance;
    chat.input = 'My question';
    chat.send();
    http
      .expectOne('/api/chat')
      .flush('Could not get an AI reply. Please try again.', {
        status: 502,
        statusText: 'Bad Gateway',
      });
    await fixture.whenStable();
    expect(chat.input).toBe('My question');
    expect(chat.current.messages).toHaveLength(2);
    chat.send();
    const retry = http.expectOne('/api/chat');
    expect(retry.request.body.conversation_id).toBe(1);
    retry.flush(reply('Recovered'));
    expect(chat.current.messages).toHaveLength(4);
    expect(chat.error()).toBe('');
  });

  it('creates a separate conversation without sending the previous chat history', async () => {
    const fixture = await createChat({}, [structuredClone(saved)]);
    const chat = fixture.componentInstance;
    chat.newChat();
    chat.input = 'A different topic';
    chat.send();
    const request = http.expectOne('/api/chat');
    expect(request.request.body.conversation_id).toBe(0);
    expect(request.request.body.history).toBeUndefined();
    request.flush(reply('New reply', 2));
    expect(chat.active).toBe(2);
    expect(chat.conversations.find((c) => c.id === 1)?.messages).toHaveLength(2);
  });

  it('only removes a saved conversation after deletion succeeds', async () => {
    const fixture = await createChat({}, [structuredClone(saved)]);
    const chat = fixture.componentInstance;
    chat.deleteChat(1);
    const failed = http.expectOne('/api/conversations/1');
    expect(failed.request.method).toBe('DELETE');
    failed.flush('Failed', { status: 500, statusText: 'Error' });
    expect(chat.current.id).toBe(1);
    chat.deleteChat(1);
    http.expectOne('/api/conversations/1').flush(null, { status: 204, statusText: 'No Content' });
    await fixture.whenStable();
    expect(chat.conversations).toHaveLength(1);
    expect(chat.current.id).toBeLessThan(0);
    expect(chat.current.messages).toEqual([]);
  });

  it('blocks sending after a load failure and allows loading to be retried', async () => {
    const fixture = await createChat();
    const chat = fixture.componentInstance;
    chat.loadConversations();
    http.expectOne('/api/conversations').flush('Unavailable', { status: 500, statusText: 'Error' });
    chat.input = 'Keep my message';
    chat.send();
    http.expectNone('/api/chat');
    expect(chat.input).toBe('Keep my message');
    expect(chat.loadFailed()).toBe(true);
    chat.loadConversations();
    http.expectOne('/api/conversations').flush([structuredClone(saved)]);
    await fixture.whenStable();
    expect(chat.loadFailed()).toBe(false);
    expect(chat.input).toBe('Keep my message');
  });

  it('preserves a Hot Topics idea when saved conversations load', async () => {
    const fixture = await createChat({ idea: 'My skincare idea' }, [structuredClone(saved)]);
    expect(fixture.componentInstance.input).toBe('My skincare idea');
    expect(fixture.componentInstance.current.messages).toEqual([]);
    expect(fixture.componentInstance.conversations).toHaveLength(2);
  });

  it('keeps Instagram optional and retains text when retrieval fails', async () => {
    const fixture = await createChat();
    const chat = fixture.componentInstance;
    chat.includeInstagram = true;
    chat.input = 'Which post got the most saves?';
    chat.send();
    const request = http.expectOne('/api/chat');
    expect(request.request.body.include_instagram).toBe(true);
    request.flush('Could not load Instagram posts.', { status: 502, statusText: 'Bad Gateway' });
    await fixture.whenStable();
    expect(chat.input).toBe('Which post got the most saves?');
    expect(chat.current.messages).toEqual([]);
    expect(fixture.nativeElement.querySelector('[role="alert"]').textContent).toContain(
      'Could not load Instagram posts.',
    );
  });
});
