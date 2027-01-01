// The hostile answers of every fake service and server the review gallery's app talks to: the checks, the import
// queue, the server's administration, its people, its anthologies, its numbers, Audiobookshelf. Temporary tooling for
// a one-off review; review_data.dart is the library itself.
import 'package:tippani/admin/admin_service.dart';
import 'package:tippani/anthologies/anthologies.dart';
import 'package:tippani/checks/checks_service.dart';
import 'package:tippani/imports/import_service.dart';
import 'package:tippani/metadata/metadata_service.dart';
import 'package:tippani/people/people_console.dart';
import 'package:tippani/quiz/quiz.dart';
import 'package:tippani/sources/sources_service.dart';
import 'package:tippani/tools/server_tools.dart';

import '../support/fake_abs.dart';
import '../support/fake_admin.dart';
import '../support/fake_anthologies.dart';
import '../support/fake_checks.dart';
import '../support/fake_console.dart';
import '../support/fake_metadata.dart';
import '../support/fake_quiz.dart';
import '../support/fake_server.dart';
import '../support/fake_sources.dart';
import '../support/fake_tools.dart';
import 'review_data.dart';
import 'review_rig.dart' show World;

class ReviewServices {
  ReviewServices(
    this.imports,
    this.checks,
    this.admin,
    this.console,
    this.metadata,
    this.quiz,
    this.tools,
    this.sources,
    this.anthologies,
  );
  final FakeImports imports;
  final FakeChecks checks;
  final FakeAdmin admin;
  final FakeConsole console;
  final FakeMetadata metadata;
  final FakeQuiz quiz;
  final FakeTools tools;
  final FakeSources sources;
  final FakeAnthologies anthologies;

  static ReviewServices make({bool empty = false}) {
    final imports = FakeImports();
    final checks = FakeChecks();
    final admin = FakeAdmin();
    final console = FakeConsole();
    final metadata = FakeMetadata();
    final quiz = FakeQuiz();
    final tools = FakeTools();
    final sources = FakeSources();
    final anth = FakeAnthologies();
    if (empty) {
      console
        ..peopleRows = []
        ..characterRows = []
        ..orphanCount = const Orphans(people: 0, characters: 0);
      metadata
        ..worksList = const []
        ..dups = [];
      return ReviewServices(
        imports,
        checks,
        admin,
        console,
        metadata,
        quiz,
        tools,
        sources,
        anth,
      );
    }

    // ---- the import queue: a batch per importer, with every state a staged work can be in
    imports.staging = Staging(
      pending: 1234,
      total: 1234,
      batches: [
        const StagedBatch(
          id: 1,
          source: 'kindle_clippings',
          filename: 'My Clippings.txt',
          works: 12,
          quotes: 340,
        ),
        StagedBatch(
          id: 2,
          source: 'markdown',
          filename: '$s200.md',
          works: 1,
          quotes: 1,
        ),
        const StagedBatch(
          id: 3,
          source: 'readwise',
          filename:
              'readwise-export-2026-12-18 (1) (2) (final) (really final).csv',
          works: 400,
          quotes: 880,
        ),
        const StagedBatch(
          id: 4,
          source: 'koreader',
          filename: 'পথের পাঁচালী.sdr',
          works: 1,
          quotes: 13,
        ),
      ],
      works: [
        const StagedWork(
          id: 1,
          batchId: 1,
          kind: 'book',
          title: 'Dracula',
          author: 'Bram Stoker',
          year: 1897,
          quotes: 120,
          targetId: 9,
          targetTitle: 'Dracula',
          targetYear: 1897,
          ambiguous: true,
          pinned: false,
        ),
        StagedWork(
          id: 2,
          batchId: 2,
          kind: 'book',
          title: s200,
          author: sixAuthors,
          year: 0,
          quotes: 1,
          targetId: 0,
          targetTitle: '',
          targetYear: 0,
          ambiguous: false,
          pinned: false,
        ),
        const StagedWork(
          id: 3,
          batchId: 3,
          kind: 'movie',
          title: 'The General',
          author: '',
          year: 1926,
          quotes: 7,
          targetId: 4,
          targetTitle: 'The General',
          targetYear: 1926,
          ambiguous: false,
          pinned: true,
        ),
        const StagedWork(
          id: 4,
          batchId: 4,
          kind: 'book',
          title: bengaliTitle,
          author: bengaliAuthor,
          year: 1929,
          quotes: 13,
          targetId: 0,
          targetTitle: '',
          targetYear: 0,
          ambiguous: false,
          pinned: false,
        ),
        const StagedWork(
          id: 5,
          batchId: 3,
          kind: 'quote',
          title: '',
          author: '',
          year: 0,
          quotes: 3,
          targetId: 0,
          targetTitle: '',
          targetYear: 0,
          ambiguous: false,
          pinned: false,
        ),
        const StagedWork(
          id: 6,
          batchId: 3,
          kind: 'book',
          title: arabicTitle,
          author: arabicAuthor,
          year: 0,
          quotes: 2,
          targetId: 0,
          targetTitle: '',
          targetYear: 0,
          ambiguous: false,
          pinned: false,
        ),
      ],
      quotes: [
        StagedQuote(
          id: 1,
          workId: 1,
          text: 'Listen to them, the children of the night.',
          note: '',
          translation: '',
          color: 'yellow',
          favorite: true,
          chapter: 'Chapter II',
          location: '22',
          character: 'Count Dracula',
          actor: '',
          timestamp: '',
          tags: const ['gothic', 'night'],
        ),
        StagedQuote(
          id: 2,
          workId: 2,
          text: tenThousand,
          note: longNote,
          translation: '',
          color: 'pink',
          favorite: false,
          chapter: longChapter,
          location: 'xii',
          character: '',
          actor: '',
          timestamp: '',
          tags: fortyTags,
        ),
        const StagedQuote(
          id: 3,
          workId: 3,
          text: 'A dialogue line from a film, with a timestamp.',
          note: '',
          translation: '',
          color: 'blue',
          favorite: false,
          chapter: '',
          location: '',
          character: 'Johnnie Gray',
          actor: 'Buster Keaton',
          timestamp: '99:59:59',
          tags: [],
        ),
        const StagedQuote(
          id: 4,
          workId: 4,
          text: bengaliQuote,
          note: '',
          translation: 'A long Bengali quote.',
          color: 'green',
          favorite: false,
          chapter: 'প্রথম অধ্যায়',
          location: '১২',
          character: '',
          actor: '',
          timestamp: '',
          tags: ['বাংলা'],
        ),
        const StagedQuote(
          id: 5,
          workId: 5,
          text: 'Yes.',
          note: '',
          translation: '',
          color: 'yellow',
          favorite: false,
          chapter: '',
          location: '',
          character: '',
          actor: '',
          timestamp: '',
          tags: [],
        ),
        const StagedQuote(
          id: 6,
          workId: 6,
          text: arabicQuote,
          note: '',
          translation: '',
          color: 'purple',
          favorite: false,
          chapter: '',
          location: '',
          character: '',
          actor: '',
          timestamp: '',
          tags: [],
        ),
      ],
    );
    imports.places = [
      const WorkChoice('book', 1, 'Dracula', 1897, 'Bram Stoker'),
      WorkChoice('book', 2, s200, 2001, sixAuthors),
      const WorkChoice('movie', 3, 'The General', 1926, ''),
    ];

    // ---- checks: stray marks of every rule, corrections of every bucket, times and places
    checks.scan = CleanupScan(
      rules: cleanupRuleWords.keys.toList(),
      open: 1000,
      ignored: 42,
      truncated: true,
      items: [
        for (final (i, rule) in cleanupRuleWords.keys.indexed)
          CleanupItem(
            kind: i.isEven ? 'annotation' : 'dialogue',
            id: i + 1,
            workId: i + 1,
            workTitle: i == 0
                ? s200
                : (i == 1 ? bengaliTitle : 'Work ${i + 1}'),
            findings: [
              CleanupFinding(
                rule: rule,
                field: 'quote',
                snippet: '…the  word\u200b , here…',
                afterSnippet: i == 3 ? '' : '…the word, here…',
                count: i == 2 ? 999 : 1,
                hash: 'h$i',
                ignored: false,
              ),
              if (i == 0)
                CleanupFinding(
                  rule: 'double-space',
                  field: 'note',
                  snippet: longNote.substring(0, 300),
                  afterSnippet: 'fixed',
                  count: 3,
                  hash: 'h-note',
                  ignored: false,
                ),
            ],
          ),
      ],
    );
    checks.corrected = CorrectionsScan(
      proposals: [
        for (final (i, b) in correctionBuckets.keys.indexed)
          Correction(
            kind: i.isEven ? 'book' : 'movie',
            id: i + 1,
            workId: i + 1,
            workTitle: i == 0 ? s200 : 'Work ${i + 1}',
            quote: i == 1
                ? tenThousand.substring(0, 900)
                : 'It was the best of times , it was the worst of times.',
            proposed: i == 1
                ? tenThousand.substring(0, 880)
                : 'It was the best of times, it was the worst of times.',
            from: 'kindle',
            to: 'epub',
            bucket: b,
            edited: i == 2,
          ),
      ],
      wrongFile: [
        WrongFile('book', 1, s200, 998, 999),
        const WrongFile('movie', 2, 'The General', 1, 1),
      ],
    );
    checks.located = [
      for (final (i, b) in ['exact', 'near', 'fuzzy', 'chapter'].indexed)
        LocatorProposal(
          kind: i.isEven ? 'dialogue' : 'annotation',
          id: i + 1,
          quote: i == 0 ? 'A dialogue line.' : 'A quote whose page moved.',
          workId: i + 1,
          workTitle: i == 0 ? 'The Endless Show' : s200,
          season: i == 0 ? 99 : 0,
          episode: i == 0 ? 200 : 0,
          current: i == 0 ? '0:00' : 'xii',
          currentEnd: i == 0 ? '99:59:59' : '',
          proposed: i == 0 ? '00:42:17' : '1,024',
          proposedEnd: i == 0 ? '00:42:19' : '',
          evidence: 'The subtitle file says so, in a sentence long enough to wrap onto a second line.',
          bucket: b,
          currentChapter: i == 3 ? longChapter : '',
          proposedChapter: i == 3 ? 'Chapter 1' : '',
        ),
    ];
    checks.count = const CheckCounts(
      strayMarks: 1000,
      corrections: 10,
      locators: 4,
    );

    // ---- the server's administration
    admin.usersList
      ..clear()
      ..addAll([
        const AdminUser(
          id: 1,
          username: 'reviewer',
          isAdmin: true,
          createdAt: '2020-01-01 00:00:00',
        ),
        const AdminUser(
          id: 2,
          username:
              'alexandria.the.librarian.with.a.very.long.username@example.org',
          isAdmin: false,
        ),
        const AdminUser(id: 3, username: 'বাংলা_ব্যবহারকারী', isAdmin: false),
        const AdminUser(id: 4, username: 'x', isAdmin: true),
        for (var i = 5; i <= 14; i++)
          AdminUser(id: i, username: 'user$i', isAdmin: false),
      ]);
    admin.current = [
      JobInfo(
        id: 101,
        kind: 'fill',
        state: 'running',
        subject: 'Filling details for 2,000 works',
        total: 2000,
        done: 999,
        username: 'reviewer',
        own: true,
        createdAt: DateTime.now().subtract(const Duration(hours: 3)),
      ),
      JobInfo(
        id: 102,
        kind: 'import',
        state: 'queued',
        subject: s200,
        ahead: 7,
        username: 'user5',
      ),
      const JobInfo(
        id: 103,
        kind: 'mystery-kind-the-app-does-not-know',
        state: 'queued',
        subject: '',
        ahead: 8,
      ),
    ];
    admin.past = [
      JobInfo(
        id: 90,
        kind: 'backup',
        state: 'failed',
        subject: 'Nightly backup',
        error: 'disk full: no space left on device while writing /data/backups/tippani-2026-12-18.tpbk (needed 4.2 GB, 12 MB free)',
        finishedAt: DateTime.now().subtract(const Duration(days: 1)),
        rerunnable: true,
      ),
      JobInfo(
        id: 91,
        kind: 'import',
        state: 'succeeded',
        subject: 'My Clippings.txt',
        total: 340,
        done: 340,
        finishedAt: DateTime.utc(1970, 1, 1),
        counts: const {'added': 300, 'skipped': 40},
      ),
      const JobInfo(
        id: 92,
        kind: 'fill',
        state: 'cancelled',
        subject: 'Covers',
      ),
    ];
    admin.log = [
      for (var i = 0; i < 60; i++)
        i % 7 == 0
            ? 'error: something went wrong on line $i with a message long enough to wrap twice on a narrow phone'
            : 'info: step $i',
    ];
    admin.kept = const BackupInfo(
      name: 'tippani-backup-2026-12-18T03-00-00Z-with-a-long-name.tpbk',
      created: '2026-12-18 03:00',
      size: 4294967296,
      account: 'reviewer',
    );
    admin.update = const UpdateInfo(
      current: 'v1.0.0',
      latest: 'v99.99.99-rc.1+build.2026.12.18',
      available: true,
      canSelfUpdate: false,
      guidedCommand: 'docker compose pull && docker compose up -d --force-recreate tippani-server-with-a-long-service-name',
    );
    admin.mounts = [
      const MountInfo(id: 'books', label: 'Books', path: '/library/books'),
      const MountInfo(
        id: 'films',
        label: 'Films and subtitles from the NAS',
        path: '/mnt/nas/volume1/media/films/with/a/very/deep/path',
        ok: false,
        error: 'permission denied',
      ),
    ];
    admin.orphans = 17;

    // ---- people and characters
    console.peopleRows = [
      PersonRecord(
        id: 1,
        name: hundredCharName,
        kinds: const ['author', 'actor', 'speaker'],
        works: 12,
        quotes: 500,
        spellings: const ['M. X. E. G.', 'Maria F.'],
        noPhoto: true,
      ),
      const PersonRecord(
        id: 2,
        name: 'Bram Stoker',
        kinds: ['author'],
        works: 3,
        quotes: 1,
        image: 'dracula.jpg',
      ),
      const PersonRecord(
        id: 3,
        name: 'Buster Keaton',
        kinds: ['actor', 'author'],
        works: 1,
        quotes: 3,
        image: 'broken.png',
      ),
      const PersonRecord(
        id: 4,
        name: bengaliAuthor,
        kinds: ['author'],
        works: 1,
        quotes: 1,
        noLinks: true,
        noPhoto: true,
      ),
      const PersonRecord(
        id: 5,
        name: 'X',
        kinds: ['speaker'],
        works: 0,
        quotes: 0,
        noPhoto: true,
      ),
      const PersonRecord(
        id: 6,
        name: arabicAuthor,
        kinds: ['author'],
        works: 1,
        quotes: 2,
        noPhoto: true,
      ),
      for (var i = 7; i < 40; i++)
        PersonRecord(
          id: i,
          name: 'Person number $i',
          kinds: const ['author'],
          works: 1,
          quotes: i,
          noPhoto: i.isOdd,
        ),
    ];
    console.characterRows = [
      CharacterRecord(
        id: 7,
        name: hundredCharName,
        works: 3,
        quotes: 9,
        worksIn: [
          WorkRef(kind: 'book', title: s200),
          const WorkRef(kind: 'movie', title: 'The General'),
        ],
      ),
      for (var i = 1; i <= 300; i++)
        CharacterRecord(
          id: 100 + i,
          name: 'Character number $i',
          works: 1,
          quotes: i % 4,
          worksIn: [WorkRef(kind: 'book', title: s200)],
        ),
    ];
    console.orphanCount = const Orphans(people: 999, characters: 1000);

    // ---- what the server could still find out, and works saved twice
    metadata.worksList = [
      GapWork(
        kind: 'book',
        id: 1,
        title: s200,
        creator: sixAuthors,
        gaps: const [
          'Cover',
          'Synopsis',
          'Year',
          'Genres',
          'Publisher',
          'Pages',
        ],
        quotes: 999,
      ),
      const GapWork(
        kind: 'book',
        id: 2,
        title: bengaliTitle,
        creator: bengaliAuthor,
        gaps: ['Cover'],
        cover: 'tiny.png',
        lowRes: true,
      ),
      const GapWork(
        kind: 'movie',
        id: 3,
        title: 'The General',
        cover: 'the-general.jpg',
        gaps: ['Cast'],
      ),
      const GapWork(kind: 'book', id: 4, title: 'A', gaps: ['Author']),
    ];
    metadata.dups = [
      const [
        DuplicateWork(
          kind: 'book',
          id: 10,
          title: 'Dracula',
          creator: 'Bram Stoker',
          year: 1897,
          quotes: 1,
          hasCover: true,
        ),
        DuplicateWork(
          kind: 'book',
          id: 11,
          title: 'Dracula',
          creator: 'Bram Stoker',
          year: 1997,
          quotes: 10000,
        ),
        DuplicateWork(
          kind: 'book',
          id: 12,
          title: 'DRACULA',
          creator: 'B. Stoker',
          year: 0,
          quotes: 0,
        ),
      ],
      [
        DuplicateWork(kind: 'movie', id: 20, title: s200, quotes: 3),
        DuplicateWork(
          kind: 'movie',
          id: 21,
          title: s200,
          quotes: 4,
          hasCover: true,
        ),
      ],
    ];

    // ---- the quiz
    quiz.deck = QuizDeck(
      quota: 8,
      streak: 9999,
      answeredToday: 3,
      gotToday: 2,
      forgotToday: 1,
      items: [
        QuizCard(
          kind: 'book',
          id: 7,
          direction: 'source',
          quote: tenThousand.substring(0, 600),
          title: s200,
          author: sixAuthors,
          year: 2001,
          options: [s200, 'A', bengaliTitle, oneWord],
          answer: 0,
          meta: [
            for (var i = 0; i < 4; i++)
              QuizOption(
                source: [s200, 'A', bengaliTitle, oneWord][i],
                creator: 'Someone $i',
                year: 1800 + i,
                itemKind: 'book',
                itemId: 100 + i,
              ),
          ],
        ),
        const QuizCard(
          kind: 'book',
          id: 8,
          direction: 'cloze',
          quote:
              'I went to the $clozeBlank because I wished to live deliberately.',
          title: 'Walden',
        ),
        const QuizCard(
          kind: 'screen',
          id: 9,
          direction: 'flip',
          quote: arabicQuote,
          title: arabicTitle,
          mediaType: 'movie',
        ),
      ],
    );
    quiz.practiceCards = quiz.deck.items;
    quiz.scoresValue = const QuizScores(
      dailyAnswered: 10000,
      dailyGot: 9999,
      streak: 9999,
      days: 3650,
      remaining: 0,
      quota: 8,
      practiceAnswered: 123456,
      practiceGot: 1,
      practiceSessions: 999,
    );

    // ---- the bin and the numbers
    tools.put(1, s200, kind: 'book', children: 999);
    tools.put(2, tenThousand.substring(0, 400));
    tools.put(3, bengaliQuote, kind: 'annotation');
    tools.put(4, 'X', kind: 'board');
    tools.put(5, arabicQuote, kind: 'dialogue');
    for (var i = 6; i < 30; i++) {
      tools.put(i, 'Deleted quote number $i');
    }
    tools.statsToShow = LibraryStats.fromJson({
      'annotations': 10000,
      'dialogues': 2500,
      'quotes': 123,
      'books': 5000,
      'films': 200,
      'shows': 1,
      'games': 0,
      'favorites': 999,
      'tags': 1234,
      'anthologies': 30,
      'genres': 77,
      'first_saved': '1970-01-01',
      'busiest_month': {'month': '2026-12', 'count': 4321},
      'colors': {
        'yellow': 9000,
        'green': 1,
        'blue': 0,
        'pink': 2500,
        'orange': 40,
        'purple': 7,
      },
      'top_tags': [
        {'name': longTags.first, 'count': 9999},
        {'name': 'Love', 'count': 3},
        {'name': 'love', 'count': 2},
        {'name': 'তত্ত্ব', 'count': 1},
      ],
      'most_quoted': {'title': s200, 'count': 10000},
      'most_annotated': {
        'title': s200,
        'count': 10000,
        'cover_path': 'ulysses.jpg',
      },
      'favourite_person': {'title': hundredCharName, 'count': 500},
      'daily_activity': [
        for (var i = 0; i < 365; i++)
          {
            'date': DateTime.now()
                .subtract(Duration(days: i))
                .toIso8601String()
                .substring(0, 10),
            'count': i % 9 == 0 ? 400 : i % 3,
          },
      ],
      'timeline': [
        {'year': -375, 'works': 1, 'quotes': 0},
        {'year': 0, 'works': 1, 'quotes': 0},
        {'year': 1008, 'works': 1, 'quotes': 2},
        {'year': 1897, 'works': 3, 'quotes': 10001},
        {'year': 3025, 'works': 1, 'quotes': 1},
      ],
    });

    // ---- source files
    sources.mountList = const [
      SourceMount('books', 'Books'),
      SourceMount('films', 'Films and subtitles from the NAS'),
    ];
    sources.scanNow = const ScanState(
      state: 'done',
      scanned: 123456,
      found: 999,
      unclaimed: 42,
      skipped: 7,
    );
    sources.foundList = [
      FoundFile(
        token: 't1',
        rel: 'Robert Jordan/The Wheel/$s200.epub',
        format: 'epub',
        subject: 'book',
        workId: 1,
        title: s200,
        how: 'title',
        bucket: 'review',
      ),
      const FoundFile(
        token: 't2',
        rel: 'films/The General (1926)/The.General.1926.1080p.BluRay.x264.en.srt',
        format: 'srt',
        subject: 'movie',
        workId: 2,
        title: 'The General',
        how: 'exact',
        bucket: 'sure',
      ),
      const FoundFile(
        token: 't3',
        rel: 'বাংলা/পথের পাঁচালী.epub',
        format: 'epub',
        subject: 'book',
        workId: 3,
        title: bengaliTitle,
        bucket: 'review',
      ),
      const FoundFile(
        token: 't4',
        rel: 'shows/The Endless Show/S01E200.srt',
        format: 'srt',
        subject: 'show',
        workId: 4,
        title: 'The Endless Show',
        episode: 'S01E200',
        bucket: 'sure',
      ),
    ];
    sources.attachedList = [
      AttachedSource(
        id: 1,
        subject: 'book',
        workId: 1,
        name: '$s200.epub',
        format: 'epub',
        bytes: 987654321,
        origin: 'scan',
        state: 'ok',
        createdAt: '2026-12-18',
        withContext: 999,
      ),
      const AttachedSource(
        id: 2,
        subject: 'movie',
        workId: 2,
        name: 'The.General.1926.srt',
        format: 'srt',
        bytes: 1,
        origin: 'upload',
        state: 'missing',
        createdAt: '1970-01-01',
      ),
    ];

    // ---- anthologies: one of 30 parts, one empty, one with a long name
    final big = anth.seed(
      'Thirty Passages for a Long Winter Evening',
      intro: longNote.substring(0, 800),
    );
    for (var i = 1; i <= 30; i++) {
      anth.put(
        big.id,
        AnthologyEntry(
          kind: i.isEven ? 'annotation' : 'dialogue',
          itemId: i,
          quote: i == 1
              ? tenThousand.substring(0, 1200)
              : (i == 2
                    ? bengaliQuote
                    : (i == 3 ? arabicQuote : 'Passage number $i of thirty.')),
          note: i == 4 ? longNote.substring(0, 500) : '',
          source: i == 5 ? s200 : 'Source $i',
          credit: i == 6 ? sixAuthors : 'Author $i',
          color: quoteColorsCycle[i % 6],
          language: i == 3 ? 'ar' : (i == 2 ? 'bn' : 'en'),
          locator: i == 7 ? '99:59:59' : 'p. $i',
          favorite: i % 5 == 0,
        ),
      );
    }
    anth.seed('');
    anth.seed(s200, intro: bengaliQuote);
    anth.seed('Empty anthology');
    return ReviewServices(
      imports,
      checks,
      admin,
      console,
      metadata,
      quiz,
      tools,
      sources,
      anth,
    );
  }
}

/// The server's own lists: tags, people, devices, its log, the reader's preferences.
void seedServer(FakeServer server, bool bn, World world) {
  if (bn) server.prefs['locale'] = 'bn';
  server.prefs['catName2'] = 'A category name long enough to be a sentence';
  server.prefs['catName3'] = 'প্রিয়';
  server.prefs['catHidden6'] = true;
  server.prefs['showAnthologies'] = true;
  // a real server always says which set, empty when never chosen: that draws Manuscript, its textures and all
  server.prefs['materialSet'] = '';
  var id = 1;
  for (final n in [...longTags, ...caseTags, ...fortyTags.take(12)]) {
    server.tags.add({
      'id': id++,
      'name': n,
      'color': quoteColorsCycle[id % 6],
      'style': id.isEven ? 'outline' : 'solid',
      'annotations': id * 37,
      'dialogues': id == 3 ? 10000 : 0,
    });
  }
  server.devices
    ..clear()
    ..addAll([
      {
        'id': 1,
        'name': 'Old tablet',
        'created_at': '1970-01-01 00:00:00',
        'last_seen_at': '',
      },
      {
        'id': 2,
        'name': 'A phone whose name is very long because the owner typed the full model and a nickname',
        'created_at': '2026-11-06 09:00:00',
        'last_seen_at': '2026-12-18 08:00:00',
      },
      {
        'id': 4,
        'name': 'বাংলা ফোন',
        'created_at': '2026-12-01 09:00:00',
        'last_seen_at': '2999-12-31 23:59:59',
      },
    ]);
  for (var i = 0; i < 80; i++) {
    server.logLines.add({
      'id': 1000 - i,
      'at': DateTime.now()
          .subtract(Duration(minutes: i * 7))
          .millisecondsSinceEpoch,
      'level': ['info', 'warn', 'error', 'debug'][i % 4],
      'code': i % 4 == 2 ? 'TIP-${100 + i}' : '',
      'line': i == 2
          ? 'failed to fetch https://example.com/a/very/long/url/that/does/not/wrap/nicely/because/it/has/no/spaces/at/all?and=a&query=string'
          : (i == 5
                ? longNote.substring(0, 700)
                : 'log line $i: ${['started', 'synced 10,000 quotes', 'cover missing', 'ok'][i % 4]}'),
    });
  }
  server.people['author'] = [
    {'id': 3, 'name': hundredCharName, 'image_path': '', 'signature_path': ''},
    {
      'id': 4,
      'name': 'Bram Stoker',
      'image_path': 'dracula.jpg',
      'signature_path': '',
    },
  ];
  server.personDetails[3] = {
    'id': 3,
    'name': hundredCharName,
    'kinds': ['author', 'actor', 'speaker'],
    'bio': longNote,
    'born': '-375',
    'died': '2999',
    'links': 'https://en.wikipedia.org/wiki/Somebody_with_a_very_long_article_title_(disambiguation)\nhttps://example.com/x | My site',
    'note': 'A note.',
    'image_path': 'broken.png',
    'signature_path': '',
    'aliases': ['M. X.', 'মারিয়া', 'ماريا', 'Maria the Long-Named', 'Ximena'],
    'credits': [
      for (var i = 1; i <= 25; i++)
        {
          'kind': i.isEven ? 'book' : 'movie',
          'work_id': i,
          'title': i == 1 ? s200 : 'Work $i',
          'role': ['author', 'actor', 'translator', 'editor'][i % 4],
          'year': 1900 + i,
        },
    ],
    'roles': [
      {
        'kind': 'movie',
        'work_id': 2,
        'work_title': 'The General',
        'character': 'Character number 1',
        'image': '',
      },
    ],
    'lines': [
      for (var i = 1; i <= 30; i++)
        {
          'id': i,
          'text': i == 1
              ? tenThousand.substring(0, 700)
              : 'Line $i from the person with 500 quotes.',
          'name': hundredCharName,
          'work_id': 1,
          'work_title': s200,
          'favorite': i % 3 == 0,
        },
    ],
    'quotes': 500,
    'favourites': 167,
  };
  server.personDetails[4] = {
    'id': 4,
    'name': 'Bram Stoker',
    'kinds': ['author'],
    'aliases': [],
    'credits': [],
    'roles': [],
    'lines': [],
    'image_path': 'dracula.jpg',
  };
  server.characterDetails[7] = {
    'id': 7,
    'name': hundredCharName,
    'description': longNote.substring(0, 1200),
    'image_path': '',
    'aliases': ['The Long One', 'ال طويل'],
    'appearances': [
      for (var i = 1; i <= 12; i++)
        {
          'kind': i.isEven ? 'movie' : 'book',
          'work_id': i,
          'work_title': i == 1 ? s200 : 'Work $i',
          'character': hundredCharName,
          'actor': i.isEven ? 'Actor $i' : '',
          'image': '',
        },
    ],
    'lines': [],
    'quotes': 9,
    'favourites': 0,
  };
}

/// Audiobookshelf's one book made hostile: a 12-hour book of 300 chapters with a long title.
void hostileAbs(FakeAbs abs) {
  final media = abs.book['media']! as Map<String, Object?>;
  final meta = media['metadata']! as Map<String, Object?>;
  meta['title'] = s200;
  meta['authorName'] = sixAuthors;
  meta['narratorName'] = longAuthor;
  media['duration'] = 43200.0;
  media['numChapters'] = 300;
  media['chapters'] = [
    for (var i = 0; i < 300; i++)
      {
        'id': i,
        'title': i == 1 ? longChapter : 'Chapter ${i + 1}',
        'start': i * 144.0,
        'end': (i + 1) * 144.0,
      },
  ];
  for (final (i, t) in [
    ('li-2', bengaliTitle),
    ('li-3', 'A'),
    ('li-4', arabicTitle),
    ('li-5', 'An Audiobook With No Chapters At All'),
  ].indexed) {
    abs.moreBooks.add(
      FakeAbs.makeBook(
        t.$1,
        t.$2,
        i == 0 ? bengaliAuthor : '',
        year: i == 1 ? '' : '1999',
      ),
    );
  }
}

/// Bookmarks in every stage: pending, clipped, queued, failed, transcribed (one, two, nine speakers, named and not).
List<Object?> hostileBookmarks() {
  Map<String, Object?> row(
    String uuid,
    String state, {
    String? error,
    double pos = 4142.4,
    int speakers = 1,
    bool named = false,
    String title = 'Sapiens',
    String chapter = 'Chapter 2',
    bool estimated = false,
  }) {
    final sentences = <Map<String, Object?>>[
      for (var i = 0; i < 9; i++)
        {
          'text': i == 4
              ? 'A sentence said by a speaker whose name is sixty characters long and wraps.'
              : 'Sentence number ${i + 1} of the clip.',
          'start': 10.0 + i * 10,
          'end': 19.0 + i * 10,
          'speaker': speakers <= 1 ? null : 'S${(i % speakers) + 1}',
          'words': [
            for (var w = 0; w < 6; w++)
              {
                'text': 'word$w',
                'start': 10.0 + i * 10 + w,
                'end': 10.5 + i * 10 + w,
                'estimated': estimated && w.isOdd,
                'speaker': speakers <= 1 ? null : 'S${(i % speakers) + 1}',
              },
          ],
        },
    ];
    return {
      'uuid': uuid,
      'itemId': 'li-1',
      'bookTitle': title,
      'author': sixAuthors,
      'language': 'English',
      'positionSeconds': pos,
      'chapterTitle': chapter,
      'createdAt': DateTime.now()
          .subtract(Duration(minutes: uuid.hashCode % 5000))
          .millisecondsSinceEpoch,
      'state': state,
      'transcript': state == 'transcribed'
          ? sentences.map((s) => s['text']).join(' ')
          : '',
      'hasClip': state != 'pending',
      'absSynced': uuid.hashCode.isEven,
      'transcribeError': ?error,
      'clipStartSeconds': (pos - 60).clamp(0, 1e9).toDouble(),
      'clipSeconds': 120.0,
      if (state == 'transcribed') 'sentences': sentences,
      if (named)
        'speakerNames': {
          'S1': 'Narrator',
          'S2': 'A speaker name that is sixty characters long, give or take a few',
        },
    };
  }

  return [
    row('b-pending', 'pending', title: s200),
    row('b-clipped', 'clipped'),
    row('b-queued', 'queued'),
    row(
      'b-failed',
      'clipped',
      error: 'The speech engine could not understand the audio (no_speech after 120 seconds of trying).',
    ),
    row('b-one', 'transcribed'),
    row('b-two', 'transcribed', speakers: 2, named: true),
    row('b-nine', 'transcribed', speakers: 9, estimated: true),
    row('b-start', 'transcribed', pos: 3, chapter: 'Chapter 1'),
    row('b-end', 'transcribed', pos: 43199, chapter: 'Chapter 300'),
    row('b-titled', 'titled', title: bengaliTitle, chapter: longChapter),
  ];
}

/// The phone's downloads: one finished, one half way, one failed, one waiting.
List<Object?> hostileDownloads() => [
  {
    'itemId': 'li-1',
    'title': s200,
    'author': sixAuthors,
    'narrator': longAuthor,
    'state': 'done',
    'bytesDone': 987654321,
    'bytesTotal': 987654321,
    'tracks': 300,
  },
  {
    'itemId': 'li-2',
    'title': bengaliTitle,
    'author': bengaliAuthor,
    'state': 'downloading',
    'bytesDone': 12345,
    'bytesTotal': 99999999,
    'bytesPerSecond': 1,
    'tracks': 1,
  },
  {
    'itemId': 'li-3',
    'title': 'A',
    'author': '',
    'state': 'failed',
    'error': 'storage',
    'bytesDone': 98,
    'bytesTotal': 100,
  },
  {
    'itemId': 'li-4',
    'title': arabicTitle,
    'author': '',
    'state': 'paused',
    'error': 'wifi',
  },
  {
    'itemId': 'li-5',
    'title': 'An Audiobook With No Chapters At All',
    'author': '',
    'state': 'queued',
  },
];
