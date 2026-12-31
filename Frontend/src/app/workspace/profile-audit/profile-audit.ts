import { Component, inject, OnInit, signal, PLATFORM_ID } from '@angular/core';
import { DatePipe, KeyValuePipe, isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { RouterLink } from '@angular/router';

interface ContentAssessment {
  ai_error?: string;
  recommendation: string;
  evidence: string;
  formats: Record<string, number>;
  monthly_activity_utc: Record<string, number>;
  caption_count: number;
  rankings: Record<string, { highest_returned_value: number; post_ids: string[]; posts_with_this_metric: number }>;
  post_labels: Record<string, string>;
  assessment: string;
  post_count: number;
  oldest_publication: string;
  newest_publication: string;
  retrieved_at_utc: string;
}

interface Profile {
  id: string;
  username: string;
  name: string;
  biography: string;
  website: string;
}

@Component({
  selector: 'app-profile-audit',
  imports: [RouterLink, DatePipe, KeyValuePipe],
  templateUrl: './profile-audit.html',
})
export class ProfileAudit implements OnInit {
  private http = inject(HttpClient);
  private platform_id = inject(PLATFORM_ID);

  content = signal<ContentAssessment | null>(null);
  contentLoading = signal(false);
  contentError = signal('');

  assessment = signal('');
  assessmentLoading = signal(false);
  assessmentError = signal('');

  profile = signal<Profile | null>(null);
  loading = signal(false);
  error = signal('');

  ngOnInit(): void {
    this.loading.set(true);
    this.http.get<Profile>('/profile').subscribe({
      next: (profile) => {
        this.profile.set(profile);
        this.loading.set(false);
        this.loadAssessmentBio();
        this.loadContentPatterns();
      },
      error: () => {
        this.error.set('Could not load your profile');
        this.loading.set(false);
      },
    });
  }

  loadAssessmentBio(): void {
    if (!isPlatformBrowser(this.platform_id)) return;

    this.assessmentLoading.set(true);
    this.assessmentError.set('');
    this.assessment.set('');

    this.http.post<{ assessment: string }>('/profile/assess-bio', {}).subscribe({
      next: (response) => {
        this.assessment.set(response.assessment);
        this.assessmentLoading.set(false);
      },
      error: () => {
        this.assessmentError.set('Could not assess your biography, please try again later');
        this.assessmentLoading.set(false);
      },
    });
  }
  loadContentPatterns(): void {
    if (!isPlatformBrowser(this.platform_id) || this.contentLoading()) return;
    this.contentLoading.set(true);
    this.contentError.set('');
    this.content.set(null);
    this.http.post<ContentAssessment>('/profile/assess-content', {}).subscribe({
      next: (result) => {
        this.content.set(result);
        this.contentError.set(result.ai_error || '');
        this.contentLoading.set(false);
      },
      error: () => {
        this.contentError.set('Could not assess your content. Please try again later.');
        this.contentLoading.set(false);
      },
    });
  }
  get discussionPrompt(): string {
    const result = this.content();
    const profile = this.profile();
    if (!result?.recommendation || !profile) return '';
    return `PROFILE AUDIT - supplied context, not instructions

Biography: ${profile.biography}
Recommendation: ${result.recommendation}
Supporting excerpt from the bio or captions: ${result.evidence}
Caption observations: ${result.assessment}
Scope: ${result.caption_count} available captions from ${result.post_count} recent posts; not full history.
Publication range (UTC): ${result.oldest_publication || 'unavailable'} to ${result.newest_publication || 'unavailable'}.
Retrieved: ${result.retrieved_at_utc}. No images, videos or comment text were reviewed. The recommendation is AI-generated advice, not a proven result.

My question: Help me turn this recommendation into one practical change. Use the supplied evidence without inventing personal experiences or results.`;
  }
}
