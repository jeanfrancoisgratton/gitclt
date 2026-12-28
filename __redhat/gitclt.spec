%define debug_package   %{nil}
%define _build_id_links none
%define _name gitclt
%define _prefix /opt
%define _version 1.13.0
%define _rel 1
%define _arch x86_64
%define _binaryname gitclt

Name:       gitclt
Version:    %{_version}
Release:    %{_rel}
Summary:    forgejo / github management tool

Group:      Repo management
License:    GPL-3.0-or-later
URL:        https://git.famillegratton.net:3000/devops/gitclt.git

Source0:    %{name}-%{_version}.tar.gz
BuildRequires: gcc

%description
forgejo / github management tool

%prep
%autosetup

%build
cd src
go mod download
PATH=$PATH:/opt/go/bin go vet ./...
PATH=$PATH:/opt/go/bin go test ./...
MODPATH=$(PATH=$PATH:/opt/go/bin go list -m)
BUILDDATE=$(date -u +%Y-%m-%d)
PATH=$PATH:/opt/go/bin CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid= -X ${MODPATH}/cmd.buildVersion=%{_version} -X ${MODPATH}/cmd.buildDate=${BUILDDATE}" -o %{_builddir}/%{name}-%{version}/%{_binaryname} .

%clean
rm -rf $RPM_BUILD_ROOT

%pre

%install
rm -rf %{buildroot}
install -Dpm 0755 %{_builddir}/%{name}-%{version}/%{_binaryname} %{buildroot}%{_bindir}/%{_binaryname}

%post

%preun

%postun

%files
%defattr(0755,root,root,-)
%{_bindir}/%{_binaryname}


%changelog
* Mon Dec 28 2026 Binary package builder <builder@famillegratton.net> 1.13.0-1
- fully migrated to helperFunctions/v6
- chore: update changelog for 1.12.1-1

* Wed Dec 23 2026 Binary package builder <builder@famillegratton.net> 1.12.1-1
- minor gitlab fixes
- version bump to trigger ci/cd
- feature: added gitlab support
- GitLab groundwork: gitlab server type on a stub backend, nested group owners
- refactoring: moved directories around, no functional effect
- chore: update changelog for 1.11.0-1

* Wed Dec 02 2026 Binary package builder <builder@famillegratton.net> 1.11.0-1
- removed the newly-created release recreate, split of delete/delete-asset
- housekeeping: version bump
- housekeeping: version bump
- chore: update changelog for 1.10.0-1

* Tue Dec 01 2026 Binary package builder <builder@famillegratton.net> 1.10.0-1
- feature: added release download-asset and release recreate
- housekeeping: version bump, builddeps update
- Merge branch 'main' into develop
- chore: update changelog for 1.9.0-1
- chore: update changelog for 1.8.0-1

* Thu Nov 12 2026 Binary package builder <builder@famillegratton.net> 1.9.0-1
- feature: branch ls and get show parent, upstream, default-branch comparison, CI state and open pull requests
- breaking: re-aligned gitclt with the refactored gitoperationslib
- version bump, prepping for refactoring

* Thu Nov 12 2026 Binary package builder <builder@famillegratton.net> 1.8.0-1
- feature: long lists and detail views are paged, with the table header kept on top
- feature: adding runner subcommands
- feature: branch rm and rename act on the server only, no git client needed
- feature: history ls defaults to the checked out branch and warns about unpushed commits
- chore: update changelog for 1.7.1-1

* Wed Nov 11 2026 Binary package builder <builder@famillegratton.net> 1.7.1-1
- enhancement: cosmetic change in how true/false is output
- Merge branch 'main' into develop
- chore: update changelog for 1.7.0-1

* Wed Nov 11 2026 Binary package builder <builder@famillegratton.net> 1.7.0-1
- chore: version bump
- feature: repo create turns Actions on by default
- chore: update changelog for 1.6.0-1

* Sat Nov 07 2026 Binary package builder <builder@famillegratton.net> 1.6.0-1
- feature: workflow management, issue management refinements
- chore: update changelog for 1.5.1-1

* Fri Nov 06 2026 Binary package builder <builder@famillegratton.net> 1.5.1-1
- enhancement: TUI : changed fg + bg colours in many ls commands
- chore: update changelog for 1.5.0-1

* Fri Nov 06 2026 Binary package builder <builder@famillegratton.net> 1.5.0-1
- feature: secret, variable and collaborator commands
- bugs: issue commands, what real GitHub showed
- Merge branch 'main' into develop
- chore: update changelog for 1.4.0-1

* Fri Nov 06 2026 Binary package builder <builder@famillegratton.net> 1.4.0-1
- feature: issue
- feature: webhook commands (user, system, default, repo, org)
- added pr, issues, tags fixes, etc
- builddeps update
- completed ssh keys and avatars management
- chore: update changelog for 1.3.0-1

* Wed Nov 04 2026 Binary package builder <builder@famillegratton.net> 1.3.0-1
- feature: allow otp support wherever needed
- bugs: various repo-related fixes
- version bump
- feature : branch protection
- Merge branch 'main' into develop
- chore: update changelog for 1.2.0-1

* Wed Nov 04 2026 Binary package builder <builder@famillegratton.net> 1.2.0-1
- updated builddeps
- feature: added token management
- chore: update changelog for 1.1.0-1

* Fri Oct 30 2026 Binary package builder <builder@famillegratton.net> 1.1.0-1
- feature: added the history command, releasing 1.1.0
- chore: update changelog for 1.0.0-1

* Thu Oct 29 2026 Binary package builder <builder@famillegratton.net> 1.0.0-1
- housekeeping: completed a prod-ready version of the tool
- feature: pr management
- chore: update changelog for 0.50.0-1

* Thu Oct 29 2026 Binary package builder <builder@famillegratton.net> 0.50.0-1
- housekeeping: version bump
- feature: tag commands (remote-only), changelog for 0.50.0
- feature: release edit and release publish
- Merge branch 'feature/release' into develop
- enhancement release command name changes
- chore: update changelog for 0.30.0-2
- housekeeping: release bump
- chore: update changelog for 0.30.0-1

* Thu Oct 29 2026 Binary package builder <builder@famillegratton.net> 0.30.0-2
- housekeeping: release bump
- chore: update changelog for 0.30.0-1

* Thu Oct 29 2026 Binary package builder <builder@famillegratton.net> 0.30.0-1
- version bump
- feature: release delete, list, deleteassets, delete
- fix: usage text for repos.edit
- Merge branch 'feature/repo' into develop
- fixed -o usage in all commands (follow-up to previous commits)
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- chore: update changelog for 0.21.0-1
- chore: update changelog for 0.20.0-1
- enhancement: Repos().Edit() now supports changing the default branch

* Thu Oct 29 2026 Binary package builder <builder@famillegratton.net> 0.21.0-1
- feature: release upload
- feature: release upload

* Thu Oct 29 2026 Binary package builder <builder@famillegratton.net> 0.20.0-1
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- enhancement: the -o flag is no longer mandatory
- version bump
- chore: update changelog for 0.11.0-1

* Wed Oct 28 2026 Binary package builder <builder@famillegratton.net> 0.11.0-1
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- updated changelog
- Merge branch 'feature/branches' into develop
- housekeeping: new release 0.11.0
- feature: branch compare and branch rename
- feature: branch compare and branch rename
- feature: completed branch get
- chore: update changelog for 0.10.0-1

* Tue Oct 27 2026 Binary package builder <builder@famillegratton.net> 0.10.0-1
- version bump
- fixed: branch rm can now remove all local or remote branches
- feature: branch rm
- completed branch ls
- chore: update changelog for 0.9.0-1

* Mon Oct 26 2026 Binary package builder <builder@famillegratton.net> 0.9.0-1
- housekeeping: version bump
- feature: added a new 'wipe' command to fully remove a user
- chore: update changelog for 0.8.2-2
- enhancement: clarifying header titles
- chore: update changelog for 0.8.2-1

* Mon Oct 26 2026 Binary package builder <builder@famillegratton.net> 0.8.2-2
- enhancement: clarifying header titles
- chore: update changelog for 0.8.2-1

* Mon Oct 26 2026 Binary package builder <builder@famillegratton.net> 0.8.2-1
- feature: teams command is complete
- completed teams, and major directory restructure
- Merge branch 'main' into develop
- chore: update changelog for 0.8.0-1

* Sun Oct 25 2026 Binary package builder <builder@famillegratton.net> 0.8.0-1
- version bump
- feature: completed the org subcommand
- bug: removed duplicate field on output
- housekeeping: version bump
- feature: added org edit and org create
- housekeeping: packages renamed in a consistent manner
- chore: completed conn_cfg refactoring
- Merge branch 'feature/orgs_teams' into develop
- refactored conn_cfg
- refactored conn_cfg
- chore: ensuring that we are running a DEV version
- housekeeping: version bump
- enhancement: added full test coverage
- feature: completed org rm
- feature: added the org get command
- org list all completed
- feature: org ls completed
- chore: refactored conn_cfg -> connection
- chore: update changelog for 0.7.0-1

* Sat Oct 24 2026 Binary package builder <builder@famillegratton.net> 0.7.0-1
- housekeeping: version bump
- feature: completed user create and user edit
- feature: new command, user delete
- Merge branch 'develop' into feature/user
- Merge branch 'main' into develop
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- chore: update changelog for 0.6.0-1
- chore: version bump
- Completed user whoami, user get and user ls

* Sat Oct 24 2026 Binary package builder <builder@famillegratton.net> 0.6.0-1
- chore: version bump
- Merge branch 'develop'
- feature: completed user info
- feature: user commands
- stubbing users
- chore: update changelog for 0.5.0-1

* Wed Oct 21 2026 Binary package builder <builder@famillegratton.net> 0.5.0-1
- chore: converted CHANGELOG format to the 'Keep a Changelog' format
- housekeeping: build test on 0.5.0
- feature: completed repo create (all the repo subcommands, for that matter)
- housekeeping: version bump
- housekeeping: version bump
- feature: completed repo rm
- feature: completed repo info
- enhancement : repo ls defaults to -S ID now
- feature: completed repo ls and added bitbucket support
- version bump, removed useless packaging files
- chore: update changelog for 0.1.0-1

* Mon Oct 19 2026 Binary package builder <builder@famillegratton.net> 0.1.0-1
- feature: repo ls is completed
- Merge remote-tracking branch 'refs/remotes/origin/develop' into develop
- First attempt at repo ls
- fixed makefile
- chore (ALPINE): fixed deps
- Don't build package

