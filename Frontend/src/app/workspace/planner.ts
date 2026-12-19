import { Component, signal, ViewChild, ElementRef, OnDestroy, OnInit, DestroyRef, ChangeDetectorRef } from '@angular/core';
import { RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { map, switchMap, finalize, Subscription } from 'rxjs';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';

interface DraftMedia {
  id?: number;
  file?: File;
  name: string;
  content_type: string;
  url: string;
}
interface PlannerDraft {
  id?: number;
  hook: string;
  caption: string;
  cta: string;
  hashtags: string;
  format: string;
  date: string;
  media: DraftMedia[];
}

type DraftResponse = PlannerDraft & {
  id: number;
};

@Component({
  selector: 'app-planner',
  imports: [RouterLink, FormsModule],
  templateUrl: './planner.html',
  styleUrl: './planner.css',
})
export class Planner implements OnInit, OnDestroy {
  private http = inject(HttpClient);
  private changeDetector = inject(ChangeDetectorRef);
  private destroyRef = inject(DestroyRef);
  saving = signal(false);

  private today = new Date();
  draft: PlannerDraft = this.emptyDraft(this.localDate(this.today));
  savedDrafts = signal<Pick<DraftResponse, 'id' | 'date'>[]>([]);
  calendarLoading = signal(false);
  calendarError = signal('');
  private calendarRequest?: Subscription;
  step = signal<'view' | 'edit' | 'preview'>('edit');
  uploadError = signal('');
  previewIndex = signal(0);
  message = signal('');
  private mediaURLs = new Set<string>();
  private originalDraft = "";
  @ViewChild('draftDialog') draftDialog!: ElementRef<HTMLDialogElement>;

  selected = this.today.getDate();
  week = false;
  month = new Date(this.today.getFullYear(), this.today.getMonth(), 1);
  ngOnInit() {
    this.loadCalendarDrafts();
  }
  loadCalendarDrafts() {
    this.calendarRequest?.unsubscribe();
    this.savedDrafts.set([]);
    this.calendarLoading.set(true);
    this.calendarError.set('');
    const month = this.localDate(this.month).slice(0, 7);
    this.calendarRequest = this.http.get<Pick<DraftResponse, 'id' | 'date'>[]>('/api/drafts/calendar', {
      params: { month },
    }).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (drafts) => {
        this.savedDrafts.set(drafts);
        this.calendarLoading.set(false);
      },
      error: () => {
        this.calendarError.set('Unable to load saved draft markers. Please try again.');
        this.calendarLoading.set(false);
      },
    });
  }
  get monthLabel() {
    return this.month.toLocaleDateString('en', { month: 'long', year: 'numeric' });
  }
  get days() {
    return Array.from(
      { length: new Date(this.month.getFullYear(), this.month.getMonth() + 1, 0).getDate() },
      (_, i) => i + 1,
    );
  }
  get blanks() {
    const firstDay = this.week ? this.visibleDays[0] : 1;
    const offset =
      (new Date(this.month.getFullYear(), this.month.getMonth(), firstDay).getDay() + 6) % 7;
    return Array.from({ length: offset }, (_, i) => i);
  }
  get visibleDays() {
    return this.week
      ? this.days.filter(
          (d) =>
            Math.floor((d - 1 + ((this.month.getDay() + 6) % 7)) / 7) ===
            Math.floor((this.selected - 1 + ((this.month.getDay() + 6) % 7)) / 7),
        )
      : this.days;
  }
  private localDate(date: Date) {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
  }
  get selectedDate() {
    return this.localDate(new Date(this.month.getFullYear(), this.month.getMonth(), this.selected));
  }
  get selectedDateLabel() {
    return new Date(
      this.month.getFullYear(),
      this.month.getMonth(),
      this.selected,
    ).toLocaleDateString('en', {
      weekday: 'short',
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    });
  }
  isToday(day: number) {
    const today = new Date();
    return (
      day === today.getDate() &&
      this.month.getMonth() === today.getMonth() &&
      this.month.getFullYear() === today.getFullYear()
    );
  }
  goToToday() {
    const today = new Date();
    this.month = new Date(today.getFullYear(), today.getMonth(), 1);
    this.selected = today.getDate();
    this.loadCalendarDrafts();
  }
  shift(delta: number) {
    this.month = new Date(this.month.getFullYear(), this.month.getMonth() + delta, 1);
    this.selected = 1;
    this.loadCalendarDrafts();
  }

  private emptyDraft(date: string): PlannerDraft {
    return { hook: '', caption: '', cta: '', hashtags: '', format: 'Image', date, media: [] };
  }
  openDate(day: number) {
    this.selected = day;
    this.message.set('');
    this.uploadError.set('');
    this.previewIndex.set(0);

    const date = this.selectedDate;

    this.http
      .get<DraftResponse>('/api/drafts', {
        params: { date },
      })
      .subscribe({
        next: (response) => {
          this.draft = {
            ...response,
            media: response.media ?? [],
          };

          this.originalDraft = this.draftSnapshot();
          this.step.set('view');
          this.draftDialog.nativeElement.showModal();
          this.changeDetector.markForCheck();
        },

        error: (error) => {
          if (error.status === 404) {
            this.draft = this.emptyDraft(date);
            this.originalDraft = this.draftSnapshot();
            this.step.set('edit');
            this.draftDialog.nativeElement.showModal();
            this.changeDetector.markForCheck();
          } else {
            this.message.set('Unable to load the draft. Please try again.');
          }
        },
      });
  }
  hasDraft(day: number) {
    const date = this.localDate(new Date(this.month.getFullYear(), this.month.getMonth(), day));
    return this.savedDrafts().some((draft) => draft.date === date);
  }
  addFiles(event: Event) {
    const input = event.target as HTMLInputElement;
    this.uploadError.set('');
    for (const file of Array.from(input.files ?? [])) {
      if (!file.type.startsWith('image/') && !file.type.startsWith('video/')) {
        this.uploadError.set('Only image and video files can be added.');
        continue;
      }
      const url = URL.createObjectURL(file);
      this.mediaURLs.add(url);
      this.draft.media.push({ file, url, name: file.name, content_type: file.type });
    }
    this.suggestFormat();
    input.value = '';
  }
  removeFile(index: number) {
    this.draft.media.splice(index, 1);
    this.suggestFormat();
    this.releaseUnusedMedia();
  }
  private suggestFormat() {
    this.draft.format =
      this.draft.media.length > 1
        ? 'Carousel'
        : this.draft.media[0]?.content_type.startsWith('video/')
          ? 'Reel'
          : 'Image';
  }
  private draftSnapshot() {
    const { media, ...text } = this.draft;
    return JSON.stringify({ ...text, media: media.map((item) => item.id ?? item.url) });
  }
  get hasDraftChanges() {
    return this.draftSnapshot() !== this.originalDraft;
  }
  previewDraft() {
    if (!this.validateMedia()) return;
    this.previewIndex.set(0);
    this.step.set('preview');
  }
  private validateMedia() {
    const media = this.draft.media;
    if (
      media.length &&
      ((this.draft.format === 'Reel' &&
        (media.length !== 1 || !media[0].content_type.startsWith('video/'))) ||
        (this.draft.format === 'Image' &&
          (media.length !== 1 || !media[0].content_type.startsWith('image/'))) ||
        (this.draft.format === 'Carousel' && media.length < 2))
    ) {
      this.uploadError.set(
        'Choose Image for one image, Reel for one video, or Carousel for multiple images/videos.',
      );
      return false;
    }
    this.uploadError.set('');
    return true;
  }
  saveDraft() {
    if (this.saving() || this.step() !== 'preview' || !this.hasDraftChanges || !this.validateMedia()) return;
    const { media, ...textDraft } = this.draft;
    const form = new FormData();
    form.append('keep', JSON.stringify(media.filter((item) => item.id !== undefined).map((item) => item.id)));
    for (const item of media) {
      if (item.file) form.append('files', item.file);
    }
    this.saving.set(true);
    this.uploadError.set('');
    this.http.post<DraftResponse>('/api/drafts', textDraft).pipe(
      switchMap((saved) => this.http.post<DraftMedia[]>(`/api/drafts/${saved.id}/media`, form)
        .pipe(map((media) => ({ ...saved, media })))),
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.saving.set(false)),
    ).subscribe({
      next: (saved) => {
        this.savedDrafts.update((drafts) => [...drafts.filter((draft) => draft.date !== saved.date), saved]);
        this.message.set('Draft and media saved.');
        this.closeDraft();
      },
      error: (error) => {
        this.uploadError.set(typeof error.error === 'string' ? error.error : 'Unable to save media. Your text may already be saved. Please try again.');
      },
    });
  }
  deleteDraft() {
    if (!this.draft.id || this.saving() || this.step() !== 'view') return;
    const date = this.draft.date;
    this.saving.set(true);
    this.uploadError.set('');
    this.http.delete(`/api/drafts/${this.draft.id}`).pipe(
      takeUntilDestroyed(this.destroyRef),
      finalize(() => this.saving.set(false)),
    ).subscribe({
      next: () => {
        this.savedDrafts.update((drafts) => drafts.filter((item) => item.date !== date));
        this.message.set('Draft and media deleted.');
        this.closeDraft();
      },
      error: () => this.uploadError.set('Unable to delete the draft. Please try again.'),
    });
  }
  closeDraft() {
    this.draftDialog.nativeElement.querySelectorAll('video').forEach((video) => video.pause());
    this.draftDialog.nativeElement.close();
    this.draft = this.emptyDraft(this.selectedDate);
    this.releaseUnusedMedia();
  }
  private releaseUnusedMedia() {
    const used = new Set(
      this.draft.media.map((media) => media.url),
    );
    for (const url of this.mediaURLs) {
      if (!used.has(url)) {
        URL.revokeObjectURL(url);
        this.mediaURLs.delete(url);
      }
    }
  }
  ngOnDestroy() {
    for (const url of this.mediaURLs) URL.revokeObjectURL(url);
  }
}
