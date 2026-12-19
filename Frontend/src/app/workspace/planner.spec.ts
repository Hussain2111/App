import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter } from '@angular/router';
import { vi } from 'vitest';
import { Planner } from './planner';

describe('Planner saved media', () => {
  let http: HttpTestingController;
  beforeEach(async () => {
    await TestBed.configureTestingModule({ imports: [Planner], providers: [
      provideHttpClient(), provideHttpClientTesting(), provideRouter([]),
    ] }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });
  afterEach(() => { http.verify(); });

  it('renders stored media every time the same draft is reopened', async () => {
    const fixture = TestBed.createComponent(Planner);
    fixture.detectChanges();
    http.expectOne((r) => r.url === '/api/drafts/calendar').flush([]);
    const planner = fixture.componentInstance;
    const dialog = fixture.nativeElement.querySelector('dialog');
    dialog.showModal = vi.fn();
    dialog.close = vi.fn();
    const saved = {
      id: 1, date: planner.selectedDate, format: 'Image', hook: 'Saved hook',
      caption: 'Saved text', cta: '', hashtags: '',
      media: [{ id: 7, name: 'photo.png', content_type: 'image/png', url: '/api/drafts/1/media/7' }],
    };
    planner.openDate(planner.selected);
    http.expectOne((r) => r.url === '/api/drafts').flush(saved);
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelector('.media-preview img')?.getAttribute('src')).toBe('/api/drafts/1/media/7');
    fixture.nativeElement.querySelector('[aria-label="Close draft"]').click();
    await fixture.whenStable();
    planner.openDate(planner.selected);
    await fixture.whenStable();
    http.expectOne((r) => r.url === '/api/drafts').flush(saved);
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelector('.media-preview img')?.getAttribute('src')).toBe('/api/drafts/1/media/7');
    expect(fixture.nativeElement.textContent).toContain('Saved text');
    expect(fixture.nativeElement.textContent).not.toContain('No media attached yet.');
    planner.saveDraft();
    http.expectNone((r) => r.method === 'POST');
    const edit = Array.from(fixture.nativeElement.querySelectorAll('button'))
      .find((button) => (button as HTMLButtonElement).textContent?.trim() === 'Edit draft') as HTMLButtonElement;
    edit.click();
    await fixture.whenStable();
    const caption = fixture.nativeElement.querySelector('#caption');
    caption.value = 'Edited caption';
    caption.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    planner.saveDraft();
    http.expectNone((r) => r.method === 'POST');
    planner.previewDraft();
    await fixture.whenStable();
    planner.saveDraft();
    const textSave = http.expectOne((r) => r.url === '/api/drafts' && r.method === 'POST');
    expect(textSave.request.body.caption).toBe('Edited caption');
    textSave.flush({ ...saved, caption: 'Edited caption', media: null });
    const upload = http.expectOne('/api/drafts/1/media');
    expect(upload.request.body.get('keep')).toBe('[7]');
    expect(upload.request.body.getAll('files')).toHaveLength(0);
    upload.flush(saved.media);
    await fixture.whenStable();
    planner.openDate(planner.selected);
    await fixture.whenStable();
    http.expectOne((r) => r.url === '/api/drafts').flush({ ...saved, caption: 'Edited caption' });
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelector('.media-preview img')?.getAttribute('src')).toBe('/api/drafts/1/media/7');
    expect(fixture.nativeElement.textContent).toContain('Edited caption');

  });

  it('requires Preview then Confirm, while Discard sends no save request', async () => {
    const fixture = TestBed.createComponent(Planner);
    fixture.detectChanges();
    http.expectOne((r) => r.url === '/api/drafts/calendar').flush([]);
    const planner = fixture.componentInstance;
    const dialog = fixture.nativeElement.querySelector('dialog');
    dialog.showModal = vi.fn();
    dialog.close = vi.fn();
    const button = (label: string) => Array.from(fixture.nativeElement.querySelectorAll('button'))
      .find((element) => (element as HTMLButtonElement).textContent?.trim() === label) as HTMLButtonElement | undefined;
    const openNew = async () => {
      planner.openDate(planner.selected);
      http.expectOne((r) => r.url === '/api/drafts').flush('No draft', { status: 404, statusText: 'Not Found' });
      await fixture.whenStable();
    };
    await openNew();
    expect(button('Confirm')).toBeUndefined();
    button('Discard')!.click();
    http.expectNone((r) => r.method === 'POST');
    await openNew();
    const caption = fixture.nativeElement.querySelector('#caption');
    caption.value = 'New draft text';
    caption.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    button('Preview')!.click();
    await fixture.whenStable();
    expect(button('Confirm')).toBeDefined();
    http.expectNone((r) => r.method === 'POST');
    button('Go Back')!.click();
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelector('#caption').value).toBe('New draft text');
    button('Preview')!.click();
    await fixture.whenStable();
    button('Confirm')!.click();
    http.expectOne((r) => r.url === '/api/drafts' && r.method === 'POST').flush({
      id: 9, date: planner.selectedDate, caption: 'New draft text', format: 'Image', hook: '', cta: '', hashtags: '', media: [],
    });
    http.expectOne('/api/drafts/9/media').flush([]);
    await fixture.whenStable();
    expect(dialog.close).toHaveBeenCalledTimes(2);
  });


  it('loads persisted markers initially and when the displayed month changes', async () => {
    const fixture = TestBed.createComponent(Planner);
    fixture.detectChanges();
    const planner = fixture.componentInstance;
    const first = http.expectOne((r) => r.url === '/api/drafts/calendar');
    expect(first.request.params.get('month')).toBe(planner.selectedDate.slice(0, 7));
    first.flush([{ id: 4, date: planner.selectedDate }]);
    await fixture.whenStable();
    expect(planner.hasDraft(planner.selected)).toBe(true);
    expect(fixture.nativeElement.querySelectorAll('.draft-label')).toHaveLength(1);
    planner.shift(1);
    const second = http.expectOne((r) => r.url === '/api/drafts/calendar');
    expect(second.request.params.get('month')).toBe(planner.selectedDate.slice(0, 7));
    second.flush([]);
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelectorAll('.draft-label')).toHaveLength(0);
    planner.goToToday();
    http.expectOne((r) => r.url === '/api/drafts/calendar').flush([{ id: 4, date: planner.selectedDate }]);
    await fixture.whenStable();
    expect(planner.hasDraft(planner.selected)).toBe(true);
  });

});
