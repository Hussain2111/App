import { Component, inject, OnInit, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { RouterLink } from '@angular/router';

interface Profile {
  id: string;
  username: string;
  name: string;
  biography: string;
  website: string;
}

@Component({
  selector: 'app-profile-audit',
  imports: [RouterLink],
  templateUrl: './profile-audit.html',
})
export class ProfileAudit implements OnInit {
  private http = inject(HttpClient);

  profile = signal<Profile | null>(null);
  loading = signal(false);
  error = signal('');
  ngOnInit(): void {
    this.loading.set(true);
    this.http.get<Profile>('/profile').subscribe({
      next: (profile) => {
        this.profile.set(profile);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Could not load your profile');
        this.loading.set(false);
      },
    });
  }
}
