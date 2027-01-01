// The scenarios of the review gallery: where to go in the app and what to photograph there. Each runs once per
// variant (light and dark at phone size; the ones marked hard also on a small phone, at 150% text, and in Bengali,
// where only the pictures marked `matrix` are taken). Temporary tooling for a one-off review.
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:tippani/detail/image_viewer.dart';
import 'package:tippani/dictionary/lookup_sheet.dart';
import 'package:tippani/harness/update_ui.dart';
import 'package:tippani/library/models.dart';
import 'package:tippani/screens/add_kind.dart';
import 'package:tippani/screens/adjust_screen.dart';
import 'package:tippani/screens/anthologies_screen.dart';
import 'package:tippani/screens/anthology_tools.dart';
import 'package:tippani/screens/board_screen.dart';
import 'package:tippani/screens/capture_screen.dart';
import 'package:tippani/screens/checks_screen.dart';
import 'package:tippani/screens/dictionaries_screen.dart';
import 'package:tippani/screens/filtered_quotes_screen.dart';
import 'package:tippani/screens/listen/abs_book_screen.dart';
import 'package:tippani/screens/listen/abs_browse_screen.dart';
import 'package:tippani/screens/listen/bookmark_portion_screen.dart';
import 'package:tippani/screens/listen/history_screen.dart';
import 'package:tippani/screens/listen/listen_settings_screen.dart';
import 'package:tippani/screens/listen/player_screen.dart';
import 'package:tippani/screens/listen/player_sheets.dart';
import 'package:tippani/screens/listen/speech_check_screen.dart';
import 'package:tippani/screens/person_screen.dart';
import 'package:tippani/screens/quiz_screen.dart';
import 'package:tippani/screens/quote_context_screen.dart';
import 'package:tippani/screens/quote_form_screen.dart';
import 'package:tippani/screens/quote_screen.dart';
import 'package:tippani/screens/saved_words_screen.dart';
import 'package:tippani/screens/share_screen.dart';
import 'package:tippani/screens/staging_screen.dart';
import 'package:tippani/screens/work_form_screen.dart';
import 'package:tippani/screens/work_read_screen.dart';
import 'package:tippani/screens/work_screen.dart';
import 'package:tippani/share/share_subject.dart';
import 'package:tippani/dictionary/dictionary_service.dart';
import 'package:tippani/dictionary/saved_words.dart';
import 'package:tippani/dictionary/pack_downloads.dart';
import 'package:tippani/theme/tabler.dart';

import '../support/fake_listen.dart';
import 'review_data.dart';
import 'review_rig.dart';

class Scenario {
  const Scenario(
    this.name,
    this.body, {
    this.world = const World(),
    this.hard = false,
  });
  final String name;
  final Future<void> Function(Rig r) body;
  final World world;
  final bool hard;
}

// ---------------------------------------------------------------- helpers

Future<void> workPage(
  Rig r,
  String key,
  String what, {
  bool matrix = false,
  int scrolls = 0,
}) async {
  final w = r.seeded.works[key]!;
  r.screen = 'Work page';
  await r.sheet(
    WorkScreen(
      store: r.lib,
      workId: w.id,
      picker: r.harness.picker,
      anthologies: r.harness.anthologies,
      lookup: r.harness.lookup,
    ),
  );
  await r.real(400);
  await r.shot('$key top', data: what, matrix: matrix);
  for (var i = 1; i <= scrolls; i++) {
    await r.scroll(600);
    await r.shot('$key scrolled $i', data: what, matrix: matrix);
  }
  await r.home();
}

Future<void> quotePage(
  Rig r,
  String key,
  String what, {
  bool matrix = false,
  int scrolls = 0,
}) async {
  final q = r.seeded.quotes[key]!;
  r.screen = 'Quote page';
  await r.sheet(
    QuoteScreen(
      store: r.lib,
      quoteId: q.id,
      picker: r.harness.picker,
      anthologies: r.harness.anthologies,
    ),
  );
  await r.shot('$key', data: what, matrix: matrix);
  for (var i = 1; i <= scrolls; i++) {
    await r.scroll(650);
    await r.shot('$key scrolled $i', data: what, matrix: matrix);
  }
  await r.home();
}

Future<void> boardsPage(Rig r, int page) async {
  await r.tab('Boards');
  for (var i = 0; i < page; i++) {
    final arrow = find.byKey(const ValueKey('board-next'));
    if (arrow.evaluate().isEmpty) return r.note('no next-page arrow on Boards');
    await r.t.tap(arrow.first, warnIfMissed: false);
    await r.settle();
    await r.real(300);
  }
}

/// The topmost route of the app's navigator, read without changing anything.
Route<dynamic>? topRoute(Rig r) {
  Route<dynamic>? top;
  Navigator.of(r.nav).popUntil((x) {
    top = x;
    return true;
  });
  return top;
}

Future<void> popTo(Rig r, Route<dynamic>? to) async {
  for (var i = 0; i < 5 && topRoute(r) != to; i++) {
    Navigator.of(r.nav).pop();
    await r.settle();
  }
}

/// The titles of the rows that open something on the page in front: every ListTile with no switch or box in it.
Future<List<String>> rowTitles(Rig r) async {
  final titles = <String>[];
  void collect() {
    for (final e in find.byType(ListTile).evaluate()) {
      final tile = e.widget as ListTile;
      if (tile.onTap == null) continue;
      final hasToggle = find
          .descendant(
            of: find.byWidget(tile),
            matching: find.byWidgetPredicate(
              (w) => w is Switch || w is Checkbox || w is Radio,
            ),
          )
          .evaluate()
          .isNotEmpty;
      if (hasToggle) continue;
      final texts = find
          .descendant(of: find.byWidget(tile), matching: find.byType(Text))
          .evaluate();
      if (texts.isEmpty) continue;
      final t = (texts.first.widget as Text).data ?? '';
      if (t.isNotEmpty && !titles.contains(t)) titles.add(t);
    }
  }

  collect();
  for (var i = 0; i < 8; i++) {
    final before = titles.length;
    await r.scroll(500);
    collect();
    if (titles.length == before && i > 1) break;
  }
  // back to the top
  for (var i = 0; i < 10; i++) {
    await r.t.dragFrom(const Offset(206, 300), const Offset(0, 800));
    await r.settle(1);
  }
  return titles;
}

const skipRows = {'Take the tour'};

/// Opens each row of the page in front in turn, photographs what it opened (and once more scrolled), and comes back.
Future<void> crawl(
  Rig r,
  String where, {
  int depth = 0,
  Future<void> Function()? reopen,
}) async {
  final titles = await rowTitles(r);
  for (final title in titles) {
    if (skipRows.contains(title)) continue;
    final before = topRoute(r);
    try {
      await _crawlRow(r, where, title, before, depth);
    } on Object catch (e) {
      r.note(
        'the row "$title" on $where stopped the crawl there: ${e.toString().split('\n').first}',
      );
      r.t.takeException();
    }
    await popTo(r, before);
    if (topRoute(r) != before && reopen != null) await reopen();
  }
}

Future<void> _crawlRow(
  Rig r,
  String where,
  String title,
  Route<dynamic>? before,
  int depth,
) async {
  {
    final ok = await r.tap(title, quiet: true);
    if (!ok) {
      r.note('could not open the row "$title" on $where');
      return;
    }
    await r.real(300);
    final after = topRoute(r);
    if (after == before) {
      return; // it changed something in place (a toggle, a check): the page is photographed anyway
    }
    r.screen = title;
    await r.shot(
      'opened from $where',
      data: 'from the hostile server and library',
    );
    final scrollable = find.byType(Scrollable).evaluate().isNotEmpty;
    if (scrollable) {
      final shotBefore = r.t.getTopLeft(find.byType(Text).first);
      await r.scroll(700);
      if (r.t.getTopLeft(find.byType(Text).first) != shotBefore) {
        await r.shot('scrolled', data: 'from the hostile server and library');
      }
    }
    if (depth > 0) {
      await crawl(r, title, depth: depth - 1);
    }
  }
}

/// Opens Settings, and with [category] the group at that place in its list; says the group's title, or null when
/// there is no such group.
Future<String?> openSettings(Rig r, [int? category]) async {
  await r.home();
  await r.tab('Settings');
  if (category == null) return null;
  final rows = find.byType(ListTile);
  // the connection rows come first; the categories are the rows with a chevron
  final cats = <Element>[
    for (final e in rows.evaluate())
      if (find
          .descendant(
            of: find.byWidget(e.widget),
            matching: find.byIcon(Ti.chevronRight),
          )
          .evaluate()
          .isNotEmpty)
        e,
  ];
  if (cats.length <= category) return null;
  final texts = find
      .descendant(
        of: find.byWidget(cats[category].widget),
        matching: find.byType(Text),
      )
      .evaluate();
  final title = texts.isEmpty
      ? 'group ${category + 1}'
      : (texts.first.widget as Text).data ?? 'group ${category + 1}';
  await r.t.tap(find.byWidget(cats[category].widget));
  await r.settle();
  await r.real();
  return title;
}

Future<void> dismiss(Rig r) async {
  final n = Navigator.of(r.nav);
  if (n.canPop()) n.pop();
  await r.settle();
}

Map<String, Object?> snap({
  double position = 30.5,
  double duration = 43200,
  int chapter = 0,
  double speed = 1,
  bool playing = true,
  double? sleep,
  bool endOfChapter = false,
  bool buffering = false,
  String? error,
  bool syncFailed = false,
  bool bookmarked = false,
  int chapters = 300,
  String title = '',
}) => {
  ...snapshotOf(
    position: position,
    duration: duration,
    chapterIndex: chapter,
    speed: speed,
    playing: playing,
    bookmarkedNow: bookmarked,
  ),
  'title': title.isEmpty ? s200 : title,
  'author': sixAuthors,
  'coverUrl': File('$fixtureCovers/dracula-audiobook.jpg').absolute.uri
      .toString(),
  'chapters': [
    for (var i = 0; i < chapters; i++)
      {
        'title': i == 1 ? longChapter : 'Chapter ${i + 1}',
        'start': i * duration / chapters,
        'end': (i + 1) * duration / chapters,
      },
  ],
  'sleepRemainingSeconds': sleep,
  'sleepEndOfChapter': endOfChapter,
  'buffering': buffering,
  'error': error,
  'syncFailed': syncFailed,
};

Future<void> player(
  Rig r,
  Map<String, Object?> s,
  String state,
  String data, {
  bool matrix = false,
}) async {
  r.backend.snapshot = s;
  r.backend.push(s);
  await r.t.pump();
  await r.real(400);
  await r.shot(state, data: data, matrix: matrix);
}

// ---------------------------------------------------------------- the scenarios

final scenarios = <Scenario>[
  // ---- Home
  Scenario('home', (r) async {
    r.screen = 'Home';
    await r.shot(
      'top',
      data: 'the full hostile library: 93 books, 10,000-quote work, 1,234 imports waiting',
      matrix: true,
    );
    for (var i = 1; i <= 4; i++) {
      await r.scroll(650);
      await r.shot(
        'scrolled $i',
        data: 'the full hostile library',
        matrix: i <= 2,
      );
    }
  }, hard: true),

  Scenario('home add sheet', (r) async {
    r.screen = 'Home';
    await r.tapIcon(Ti.plus);
    r.screen = 'Add sheet';
    await r.shot('open', data: 'the add-anything sheet', matrix: true);
    for (final (label, name) in [
      ('A line from a book', 'New quote from a book'),
      ('A line from a film', 'New quote from a film, show or game'),
      ('A quote from anywhere', 'New standalone quote form'),
      ('Speak it', 'Dictate a quote'),
      ('Import a file', 'Import a file'),
    ]) {
      await r.home();
      await r.tab('Home');
      await r.tapIcon(Ti.plus);
      if (await r.tap(label, contains: true, quiet: true)) {
        r.screen = name;
        await r.shot('opened from the add sheet', data: 'empty form');
      }
    }
  }, hard: true),

  Scenario('home search', (r) async {
    r.screen = 'Home search';
    for (final (q, what) in [
      ('the', 'a search with thousands of hits'),
      ('zzzzqqq', 'a search with no hits'),
      ('পথের', 'a Bengali search'),
      ('<script>', 'a search for HTML-looking text'),
      ('drakula', 'a misspelt search (typo tolerance)'),
    ]) {
      await r.home();
      await r.tab('Home');
      final f = find.byType(TextField);
      if (f.evaluate().isEmpty) {
        await r.tap('Search', contains: true);
      }
      await r.type(q);
      await r.t.testTextInput.receiveAction(TextInputAction.search);
      await r.settle();
      await r.real(400);
      await r.shot('results for "$q"', data: what, matrix: q == 'the');
    }
  }, hard: true),

  // ---- Boards: library, catalogue, quotes, anthologies
  Scenario('boards library', (r) async {
    await boardsPage(r, 0);
    r.screen = 'Library (books)';
    await r.shot(
      'top',
      data: 'every hostile book title and cover',
      matrix: true,
    );
    for (var i = 1; i <= 5; i++) {
      await r.scroll(900);
      await r.shot(
        'scrolled $i',
        data: 'hostile titles, covers tiny/huge/wide/tall/transparent/broken, series stacks',
        matrix: i <= 2,
      );
    }
  }, hard: true),

  Scenario('boards library tools', (r) async {
    await boardsPage(r, 0);
    r.screen = 'Library (books)';
    // filter, sort and the share/export arrow at the search bar
    for (final icon in [
      Ti.filter,
      Ti.arrowsSort,
      Ti.share,
      Ti.databaseExport,
    ]) {
      final f = find.byIcon(icon);
      if (f.evaluate().isEmpty) continue;
      await r.t.tap(f.first, warnIfMissed: false);
      await r.settle();
      await r.real();
      await r.shot(
        'after pressing a toolbar button',
        data: 'filter, sort or export sheet',
      );
      await dismiss(r);
    }
    // a long press starts selecting
    final tile = find.text('Walden');
    if (tile.evaluate().isNotEmpty) {
      await r.t.longPress(tile.first, warnIfMissed: false);
      await r.settle();
      await r.shot(
        'selecting (long press on a book)',
        data: 'bulk selection bar',
      );
    }
    await r.home();
    await boardsPage(r, 0);
    await r.type('Dracula');
    await r.shot(
      'searching "Dracula"',
      data: 'three works with the same title',
    );
    await r.type('zzzz-nothing');
    await r.shot('search with no results', data: 'no hits');
  }),

  Scenario('boards catalogue', (r) async {
    await boardsPage(r, 1);
    r.screen = 'Catalogue (films and shows)';
    await r.shot(
      'top',
      data: 'films with wide/tall/missing posters, a 200-episode show',
      matrix: true,
    );
    for (var i = 1; i <= 4; i++) {
      await r.scroll(700);
      await r.shot('scrolled $i', data: 'films and shows');
    }
  }, hard: true),

  Scenario('boards quotes', (r) async {
    await boardsPage(r, 2);
    r.screen = 'Quotes board';
    await r.shot(
      'top',
      data: 'boards with long, emoji and Bengali names; standalone quotes',
      matrix: true,
    );
    for (var i = 1; i <= 5; i++) {
      await r.scroll(700);
      await r.shot('scrolled $i', data: 'quotes of every kind and colour');
    }
  }, hard: true),

  Scenario('boards anthologies', (r) async {
    await boardsPage(r, 3);
    r.screen = 'Anthologies';
    await r.shot(
      'list',
      data: 'an anthology of 30, one with no title, one with a 200-character title, one empty',
      matrix: true,
    );
    await r.scroll(600);
    await r.shot('list scrolled', data: 'anthologies');
  }, hard: true),

  Scenario('board pages', (r) async {
    for (final k in ['plain', 'long', 'empty', 'emoji', 'bn']) {
      r.screen = 'Board';
      await r.push(
        BoardScreen(
          store: r.lib,
          boardId: r.seeded.boards[k]!.id,
          picker: r.harness.picker,
          anthologies: r.harness.anthologies,
        ),
      );
      await r.shot(
        'board "$k"',
        data: 'a board named ${r.seeded.boards[k]!.name}',
        matrix: k == 'long',
      );
      await r.home();
    }
  }, hard: true),

  Scenario('anthology pages', (r) async {
    r.screen = 'Anthology';
    final list = await r.fakes.anthologies.list();
    for (final a in list) {
      await r.push(
        AnthologyScreen(
          service: r.fakes.anthologies,
          id: a.id,
          picker: r.harness.picker,
          quiz: r.fakes.quiz,
        ),
      );
      await r.shot(
        'anthology ${a.id}',
        data: a.title.isEmpty
            ? 'an anthology with no title'
            : 'anthology "${a.title.length > 40 ? '${a.title.substring(0, 40)}…' : a.title}"',
        matrix: a.id == 1,
      );
      if (a.id == 1) {
        for (var i = 1; i <= 4; i++) {
          await r.scroll(700);
          await r.shot(
            'anthology ${a.id} scrolled $i',
            data: '30 passages: 1,200-character, Bengali, Arabic, long note, 6 authors',
          );
        }
      }
      await r.home();
    }
    r.screen = 'Anthology fill';
    await r.push(
      FillScreen(service: r.fakes.anthologies, anthology: list.first),
    );
    await r.shot('fill an anthology', data: 'the fill chooser');
    await r.home();
    r.screen = 'Anthology removed passages';
    await r.push(
      RemovedScreen(service: r.fakes.anthologies, id: list.first.id),
    );
    await r.shot('removed passages', data: 'none removed');
    await r.home();
  }, hard: true),

  // ---- works
  Scenario('work pages', (r) async {
    await workPage(
      r,
      'long-title',
      '200-character title, 6 authors, 12-person cast, 5,000-character description, 8 genres',
      matrix: true,
      scrolls: 3,
    );
    await workPage(
      r,
      'one-char',
      'a one-letter title, no author, no year, no cover',
    );
    await workPage(
      r,
      'one-word',
      'a 120-character title with no spaces, a very long author name, a very tall cover',
    );
    await workPage(
      r,
      'bengali',
      'a Bengali title and author, a very wide cover',
      matrix: true,
    );
    await workPage(
      r,
      'arabic',
      'an Arabic title (right to left), a broken cover file',
    );
    await workPage(r, 'hebrew', 'a Hebrew title (right to left)');
    await workPage(r, 'japanese', 'a Japanese title, year 1008 circa');
    await workPage(
      r,
      'bidi',
      'a title mixing English, Hebrew, Arabic and Chinese',
    );
    await workPage(
      r,
      'zalgo',
      'a title with stacked combining marks, an empty cover file',
    );
    await workPage(
      r,
      'html',
      'a title that looks like HTML, a cover the server lost',
    );
    await workPage(r, 'emoji', 'an emoji title, a transparent cover');
    await workPage(r, 'spaced', 'a title with spaces before and after');
  }, hard: true),

  Scenario('work pages 2', (r) async {
    await workPage(r, 'markdown', 'a title that looks like Markdown');
    await workPage(r, 'url', 'a title that is a long URL');
    await workPage(r, 'huge-cover', 'a 1400 by 2100 cover');
    await workPage(r, 'chinese', 'a Chinese title, a 4 by 6 pixel cover');
    await workPage(r, 'bce', 'year 375 BCE');
    await workPage(r, 'year-0', 'year 0');
    await workPage(r, 'future', 'year 3025');
    await workPage(r, 'y999', 'year 999 circa');
    await workPage(
      r,
      'dracula-1897',
      'one of three works named Dracula, rated 5 stars, finished',
    );
    await workPage(r, 'dracula-1997', 'the second Dracula, abandoned');
    await workPage(r, 'count-999', 'a work with 999 quotes');
    await workPage(r, 'count-10k', 'a work with 10,000 quotes');
    await workPage(r, 'count-1', 'a work with exactly one quote');
  }, hard: true),

  Scenario('work pages 3', (r) async {
    for (final st in [
      'none',
      'reading',
      'watching',
      'playing',
      'paused',
      'abandoned',
      'completed',
      'want-to-read-later',
    ]) {
      await workPage(
        r,
        'status-$st',
        'reading status: $st',
        scrolls: st == 'completed' ? 1 : 0,
      );
    }
    await workPage(
      r,
      'wheel-1.5',
      'number 1.5 in a series with gaps (0, 1, 1.5, 10, 100)',
    );
    await workPage(r, 'pulp-40', 'number 40 in a series of 40');
    await workPage(
      r,
      'film',
      'a silent film, watching, with a 100-character speaker',
    );
    await workPage(r, 'film-wide', 'a film with a very wide poster');
    await workPage(r, 'film-tall', 'a film with a very tall poster');
    await workPage(r, 'film-nocover', 'a film with no poster');
    await workPage(r, 'game', 'a game with a long title');
    await workPage(r, 'other', 'a work of the kind "other"');
    await workPage(r, 'ep-3', 'an episode whose title is 200 characters');
    await workPage(r, 'ep-7', 'an episode with no title of its own');
  }),

  Scenario('work stacks', (r) async {
    // opened as a reader opens one: from its card on the Library board. The app piles up only books with episode
    // titles (films never stack, and plain series stack only when grouping by series), so the serialised novel is the
    // one stack this library shows.
    await boardsPage(r, 0);
    r.screen = 'Series or show stack';
    final before = topRoute(r);
    // the board pages slide sideways, so the shelf is scrolled by hand rather than by the first scrollable found
    final card = find.text('The Pickwick Papers (serialised)');
    for (var i = 0; i < 24 && card.hitTestable().evaluate().isEmpty; i++) {
      await r.scroll(500);
    }
    if (card.hitTestable().evaluate().isEmpty) {
      r.note('the serialised novel\'s stack is not on the Library board');
    } else {
      await r.t.tap(card.hitTestable().first, warnIfMissed: false);
      await r.settle();
      await r.real(300);
      if (topRoute(r) == before) {
        r.note('pressing the stack on Boards opened nothing');
      } else {
        await r.shot(
          'a serialised novel in 3 episodes',
          data: 'a stack of three episode books',
          matrix: true,
        );
      }
    }
    await r.home();
  }, hard: true),

  Scenario('work read screen', (r) async {
    for (final (k, what) in [
      ('long-title', 'the work holding every hard quote'),
      ('count-10k', '10,000 quotes'),
      ('arabic', 'an Arabic quote'),
    ]) {
      final w = r.seeded.works[k]!;
      final qs = await r.lib.quotes(workId: w.id, limit: 400);
      r.screen = 'Reading a work\'s quotes';
      await r.push(WorkReadScreen(work: w, quotes: qs));
      await r.shot(k, data: what, matrix: k == 'long-title');
      for (var i = 1; i <= 1; i++) {
        await r.scroll(750);
        await r.shot('$k scrolled $i', data: what);
      }
      await r.home();
    }
  }, hard: true),

  Scenario('work forms', (r) async {
    r.screen = 'Edit work form';
    for (final k in ['long-title', 'bengali', 'one-char', 'film']) {
      await r.push(
        WorkFormScreen(
          store: r.lib,
          work: r.seeded.works[k],
          lookup: r.harness.lookup,
        ),
      );
      await r.shot(
        'editing $k',
        data: 'the work\'s own fields filled with hostile values',
        matrix: k == 'long-title',
      );
      await r.scroll(700);
      await r.shot('editing $k scrolled', data: 'the rest of the form');
      await r.home();
    }
    r.screen = 'New work form';
    await r.push(WorkFormScreen(store: r.lib, lookup: r.harness.lookup));
    await r.shot('empty', data: 'nothing typed', matrix: true);
    await r.type(s200);
    await r.shot(
      'a 200-character title typed',
      data: 'the confirm tick should arm',
    );
    await r.home();
    await r.push(
      WorkFormScreen(
        store: r.lib,
        lookup: r.harness.lookup,
        initialKind: WorkKind.film,
        seriesName: 'The Endless Show',
        seriesNumber: 201,
      ),
    );
    await r.shot(
      'new film in a series',
      data: 'opened from a series with number 201',
    );
    await r.home();
  }, hard: true),

  // ---- quotes
  Scenario('quote pages', (r) async {
    await quotePage(
      r,
      'ten-thousand',
      'a 10,000-character quote, page xii',
      matrix: true,
      scrolls: 3,
    );
    await quotePage(
      r,
      'fifty-lines',
      'a quote of 50 lines, page 1,024',
      scrolls: 2,
    );
    await quotePage(r, 'verse', 'indented verse, favourite, purple');
    await quotePage(r, 'one-word', 'a one-word quote');
    await quotePage(r, 'emoji', 'a quote that is only emoji', scrolls: 0);
    await quotePage(
      r,
      'arabic',
      'an Arabic quote with a translation',
      matrix: true,
    );
    await quotePage(r, 'hebrew', 'a Hebrew quote with a Hebrew speaker');
    await quotePage(
      r,
      'bengali',
      'a Bengali quote, speaker and chapter',
      matrix: true,
    );
    await quotePage(r, 'mixed', 'a quote mixing four scripts');
    await quotePage(r, 'long-note', 'a 5,000-character note', scrolls: 3);
    await quotePage(r, 'no-page', 'no page, no chapter, nothing');
    await quotePage(r, 'long-chapter', 'a very long chapter name, page 99999');
  }, hard: true),

  Scenario('quote pages 2', (r) async {
    await quotePage(r, 'forty-tags', '40 tags', matrix: true, scrolls: 2);
    await quotePage(
      r,
      'long-tags',
      'long tags, a Bengali tag, an Arabic tag, an emoji tag, Love/love/LOVE',
    );
    await quotePage(r, 'html', 'HTML-looking text');
    await quotePage(r, 'markdown', 'Markdown-looking text');
    await quotePage(r, 'url', 'URLs in the text');
    await quotePage(r, 'audio-0', 'heard at 0:00 in an audiobook');
    await quotePage(r, 'audio-end', 'heard at 99:59:59 in an audiobook');
    await quotePage(r, 'speaker-long', 'a 100-character speaker on a film');
    await quotePage(
      r,
      'zero-width',
      'invisible spaces, soft hyphens, double spaces',
    );
    await quotePage(r, '1970', 'saved on 1 January 1970', scrolls: 0);
    await quotePage(r, 'future', 'saved on 31 December 2999', scrolls: 0);
    await quotePage(
      r,
      'today',
      'saved today, on a board with a very long name',
      scrolls: 0,
    );
    for (final k in [
      'none',
      'speech',
      'letter',
      'poem',
      'song',
      'proverb',
      'essay',
      'other',
    ]) {
      await quotePage(
        r,
        'kind-$k',
        'a standalone quote of kind "$k" with every field',
        scrolls: 0,
      );
    }
    await quotePage(
      r,
      'standalone-bare',
      'a standalone quote with nothing else',
      scrolls: 0,
    );
  }, hard: true),

  Scenario('quote menus', (r) async {
    for (final k in ['ten-thousand', 'kind-poem']) {
      r.screen = 'Quote page';
      final q = r.seeded.quotes[k]!;
      await r.sheet(
        QuoteScreen(
          store: r.lib,
          quoteId: q.id,
          picker: r.harness.picker,
          anthologies: r.harness.anthologies,
        ),
      );
      for (final icon in [Ti.dotsVertical]) {
        final f = find.byIcon(icon);
        if (f.evaluate().isEmpty) continue;
        await r.t.tap(f.first, warnIfMissed: false);
        await r.settle();
        r.screen = 'Quote menu';
        await r.shot('open on $k', data: 'the menu of a quote');
        await dismiss(r);
        break;
      }
      await r.home();
    }
  }),

  Scenario('quote forms', (r) async {
    r.screen = 'Edit quote form';
    for (final k in [
      'ten-thousand',
      'forty-tags',
      'arabic',
      'kind-letter',
      'audio-end',
      'verse',
    ]) {
      final q = r.seeded.quotes[k]!;
      await r.push(QuoteFormScreen(store: r.lib, quote: q, workId: q.workId));
      await r.shot(
        'editing $k',
        data: 'a quote with hostile values',
        matrix: k == 'forty-tags',
      );
      for (var i = 1; i <= 1; i++) {
        await r.scroll(700);
        await r.shot('editing $k scrolled $i', data: 'the rest of the form');
      }
      await r.home();
    }
    r.screen = 'New quote form';
    await r.push(
      QuoteFormScreen(store: r.lib, workId: r.seeded.works['long-title']!.id),
    );
    await r.shot(
      'empty, on a work',
      data: 'on the work with the 200-character title',
      matrix: true,
    );
    await r.home();
    for (final k in [AddKind.loose, AddKind.screen, AddKind.book]) {
      await r.push(QuoteFormScreen(store: r.lib, kind: k));
      await r.shot(
        'empty, started as ${k.name}',
        data: 'a new quote of this kind',
      );
      await r.home();
    }
  }, hard: true),

  Scenario('quote context and share', (r) async {
    final q = r.seeded.quotes['dracula']!;
    r.screen = 'Quote in context';
    await r.push(
      QuoteContextScreen(quote: q, work: r.seeded.works['dracula-1897']!),
    );
    await r.shot(
      'Dracula',
      data: 'the passage around a quote (server has none)',
    );
    await r.home();
    for (final k in [
      'ten-thousand',
      'arabic',
      'bengali',
      'one-word',
      'kind-speech',
    ]) {
      final x = r.seeded.quotes[k]!;
      final w = x.workId == null ? null : await r.lib.work(x.workId!);
      r.screen = 'Share a quote';
      await r.push(ShareScreen(subject: QuoteShare(x, w)));
      await r.real(500);
      await r.shot(
        k,
        data: 'the share card of a hostile quote',
        matrix: k == 'ten-thousand',
      );
      if (k == 'ten-thousand') {
        await r.scroll(700);
        await r.shot('$k scrolled', data: 'share options');
      }
      await r.home();
    }
    final many = await r.lib.quotes(
      workId: r.seeded.works['long-title']!.id,
      limit: 50,
    );
    r.screen = 'Share many quotes';
    await r.push(
      ShareScreen(
        subject: QuotesShare(
          many,
          await r.lib.works(),
          work: r.seeded.works['long-title'],
        ),
      ),
    );
    await r.shot('a work\'s quotes', data: 'every hard quote of one work');
    await r.home();
  }, hard: true),

  Scenario('filtered quotes', (r) async {
    for (final (tag, q, title) in [
      ('Love', '', 'Love'),
      ('', 'the', 'Search: the'),
      (longTags.first, '', longTags.first),
    ]) {
      r.screen = 'Quotes with a tag or search';
      await r.push(
        FilteredQuotesScreen(
          store: r.lib,
          picker: r.harness.picker,
          title: title,
          tag: tag.isEmpty ? null : tag,
          query: q,
        ),
      );
      await r.shot(title, data: 'quotes filtered by a tag or a word');
      await r.home();
    }
  }),

  // ---- people
  Scenario('people', (r) async {
    r.screen = 'Person page';
    await r.sheet(PersonScreen(id: 3, name: hundredCharName, onFilter: (_) {}));
    await r.real(500);
    await r.shot(
      'a person with 500 quotes',
      data: '100-character name, 5 aliases, 25 credits, author and actor and speaker, broken photo',
      matrix: true,
    );
    for (var i = 1; i <= 3; i++) {
      await r.scroll(700);
      await r.shot('scrolled $i', data: 'credits and lines');
    }
    await r.home();
    await r.sheet(PersonScreen(id: 4, name: 'Bram Stoker', onFilter: (_) {}));
    await r.shot('a person with nothing', data: 'no aliases, credits or lines');
    await r.home();
    await r.sheet(
      PersonScreen(id: 999, name: 'Nobody Known', onFilter: (_) {}),
    );
    await r.shot('a person the server does not know', data: 'unknown id');
    await r.home();
    r.screen = 'Character page';
    await r.sheet(
      CharacterScreen(
        id: 7,
        name: hundredCharName,
        onFilter: (_) {},
        actor: 'Buster Keaton',
      ),
    );
    await r.real(500);
    await r.shot(
      'a character in 12 works',
      data: '100-character name, aliases in two scripts',
      matrix: true,
    );
    await r.scroll(700);
    await r.shot('scrolled', data: 'appearances');
    await r.home();
  }, hard: true),

  // ---- imports and checks
  Scenario('checks', (r) async {
    r.screen = 'Imports and checks';
    await r.push(
      ChecksScreen(
        imports: r.harness.imports,
        checks: r.harness.checks,
        library: r.lib,
        picker: r.harness.importPicker,
        auto: r.harness.auto,
      ),
    );
    await r.real(400);
    await r.shot(
      'the Imports tab',
      data: '1,234 waiting imports, 1,000 stray marks, 10 corrections, 4 locators',
      matrix: true,
    );
    final tabs = find.byType(Tab).evaluate().length;
    for (var i = 1; i < tabs; i++) {
      await r.t.tap(find.byType(Tab).at(i), warnIfMissed: false);
      await r.settle();
      await r.real(300);
      final words = find
          .descendant(of: find.byType(Tab).at(i), matching: find.byType(Text))
          .evaluate();
      final name = words.isEmpty
          ? 'tab ${i + 1}'
          : 'the ${(words.first.widget as Text).data} tab';
      await r.shot(
        name,
        data: 'every rule, bucket and proposal kind with long titles',
        matrix: i == 1,
      );
      await r.scroll(700);
      await r.shot('$name scrolled', data: 'more rows');
      await r.t.dragFrom(const Offset(206, 300), const Offset(0, 1400));
      await r.settle();
    }
    await r.home();
    r.screen = 'Bookmarks waiting';
    await r.push(
      ChecksScreen(
        imports: r.harness.imports,
        checks: r.harness.checks,
        library: r.lib,
        auto: r.harness.auto,
        initialTab: ChecksTab.bookmarks,
      ),
    );
    await r.real(400);
    await r.shot(
      'bookmarks tab',
      data: 'bookmarks pending, clipped, queued, failed, transcribed with 1/2/9 speakers',
      matrix: true,
    );
    await r.scroll(700);
    await r.shot('bookmarks scrolled', data: 'more bookmarks');
    await r.home();
  }, hard: true),

  Scenario('import review', (r) async {
    r.screen = 'Import review';
    await r.push(StagingScreen(service: r.fakes.imports));
    await r.real(400);
    await r.shot(
      'top',
      data: '4 batches (Kindle, Markdown with a 200-character name, Readwise, KOReader), ambiguous and pinned works',
      matrix: true,
    );
    for (var i = 1; i <= 4; i++) {
      await r.scroll(700);
      await r.shot(
        'scrolled $i',
        data: 'staged quotes: 10,000 characters, 40 tags, timestamp 99:59:59, Bengali, Arabic',
      );
    }
    await r.home();
  }, hard: true),

  Scenario('quiz', (r) async {
    r.screen = 'Daily quiz';
    await r.push(QuizScreen(service: r.fakes.quiz, mode: QuizMode.daily));
    await r.shot(
      'question 1',
      data: '600-character quote, 4 hostile answers (200-char, one letter, Bengali, no spaces)',
      matrix: true,
    );
    await r.scroll(600);
    await r.shot('question 1 scrolled', data: 'the answers');
    if (await r.tap('A', quiet: true)) {
      await r.tap('Submit', quiet: true);
      await r.shot('answered wrong', data: 'the wrong answer chosen');
    }
    await r.home();
    r.screen = 'Practice';
    await r.push(QuizScreen(service: r.fakes.quiz, mode: QuizMode.practice));
    await r.shot('first card', data: 'practice round');
    await r.home();
  }, hard: true),

  // ---- listening
  Scenario('player', (r) async {
    r.screen = 'Player';
    // the player closes itself when nothing is playing, so something is playing before it opens
    r.backend.snapshot = snap(position: 0);
    r.backend.push(snap(position: 0));
    await r.real(200);
    await r.push(PlayerScreen(kit: r.kit));
    await player(
      r,
      snap(position: 0),
      'at 0:00 of a 12-hour book',
      '200-character title, 6 authors, 300 chapters',
      matrix: true,
    );
    await player(
      r,
      snap(position: 43199, chapter: 299),
      'at the very end',
      'last chapter',
    );
    await player(
      r,
      snap(position: 300, chapter: 1, speed: 0.5),
      'speed 0.5×, in a chapter with a long title',
      'long chapter title',
    );
    await player(
      r,
      snap(position: 5000, chapter: 34, speed: 3, sleep: 3599),
      'speed 3×, sleep timer 59:59',
      'sleep timer',
    );
    await player(
      r,
      snap(position: 5000, chapter: 34, endOfChapter: true, playing: false),
      'paused, sleep at end of chapter',
      'paused',
    );
    await player(
      r,
      snap(position: 1000, buffering: true),
      'buffering',
      'waiting for audio',
    );
    await player(
      r,
      snap(
        position: 1000,
        error: 'The audio could not be played: the server answered 403 Forbidden for every track.',
        playing: false,
      ),
      'playback error',
      'an error from the player',
      matrix: true,
    );
    await player(
      r,
      snap(position: 1000, syncFailed: true),
      'progress could not be sent',
      'offline / sync failed',
    );
    await player(
      r,
      snap(position: 10, chapters: 1, duration: 20, title: 'A'),
      'a one-letter book of 20 seconds with one chapter',
      'tiny book',
    );
    await player(
      r,
      snap(
        position: 10,
        chapters: 0,
        duration: 7200,
        title: 'An Audiobook With No Chapters At All',
      ),
      'no chapters',
      'no chapters',
    );
    await player(
      r,
      snap(position: 1000, bookmarked: true),
      'bookmarked just now',
      'bookmark made',
    );
    r.backend.push(snap(position: 1000));
    await r.t.pump();
    for (final (name, open) in [
      ('Speed sheet', showSpeedSheet),
      ('Sleep timer sheet', showSleepSheet),
      ('Chapters sheet', showChaptersSheet),
      ('Bookmarks sheet', showBookmarksSheet),
      ('Player settings sheet', showPlayerSettingsSheet),
    ]) {
      r.screen = name;
      open(r.t.element(find.byType(PlayerScreen)), r.kit);
      await r.settle();
      await r.real(300);
      await r.shot(
        'open',
        data: name == 'Chapters sheet'
            ? '300 chapters, one with a long title'
            : 'the player\'s sheet',
        matrix: name == 'Chapters sheet',
      );
      await dismiss(r);
    }
    await r.home();
  }, hard: true),

  Scenario('floating player', (r) async {
    r.backend.snapshot = snap(position: 1234);
    r.backend.push(snap(position: 1234));
    await r.real(400);
    r.screen = 'Home';
    await r.shot(
      'with the mini player',
      data: 'a book playing, mini player over the tabs',
      matrix: true,
    );
    await r.tab('Boards');
    r.screen = 'Library (books)';
    await r.shot('with the mini player', data: 'mini player over the library');
  }, hard: true),

  Scenario('listen screens', (r) async {
    await r.tab('Downloads');
    r.screen = 'Downloads tab';
    await r.real(500);
    await r.shot(
      'top',
      data: 'Audiobookshelf: a 12-hour book of 300 chapters, Bengali and Arabic titles, no-cover books',
      matrix: true,
    );
    await r.scroll(700);
    await r.shot('scrolled', data: 'more books');
    for (final (name, w) in <(String, Widget)>[
      ('Audiobookshelf browser', AbsBrowseScreen(kit: r.kit)),
      ('Audiobook page', AbsBookScreen(kit: r.kit, itemId: 'li-1')),
      ('Audiobook page (Bengali)', AbsBookScreen(kit: r.kit, itemId: 'li-2')),
      ('Listening history', HistoryScreen(kit: r.kit)),
      ('Listening settings', ListenSettingsScreen(kit: r.kit)),
      ('Speech check', SpeechCheckScreen(kit: r.kit)),
    ]) {
      r.screen = name;
      await r.push(w);
      await r.real(500);
      await r.shot(
        'open',
        data: 'hostile audiobooks',
        matrix: name == 'Audiobook page',
      );
      await r.scroll(700);
      await r.shot('scrolled', data: 'hostile audiobooks');
      await r.home();
    }
  }, hard: true),

  Scenario('bookmark portions', (r) async {
    for (final (u, what) in [
      ('b-one', 'transcribed, one speaker'),
      ('b-two', 'two named speakers, one name 60 characters'),
      ('b-nine', 'nine unnamed speakers S1–S9, estimated word times'),
      (
        'b-start',
        'a bookmark 3 seconds into the book (window before the start)',
      ),
      ('b-end', 'a bookmark 1 second before the end of a 12-hour book'),
      ('b-failed', 'transcription failed'),
      ('b-pending', 'pending, 200-character book title'),
      ('b-titled', 'a Bengali book, long chapter'),
    ]) {
      r.screen = 'Tune a bookmark';
      await r.push(BookmarkPortionScreen(kit: r.kit, uuid: u));
      await r.real(500);
      await r.shot(u, data: what, matrix: u == 'b-two');
      await r.home();
    }
  }, hard: true),

  // ---- capture and dictionary
  Scenario('capture and adjust', (r) async {
    r.screen = 'Scan a page';
    await r.push(const CaptureScreen());
    await r.shot('open', data: 'no camera in the picture');
    await r.home();
    for (final (f, what) in [
      ('$fixtureCovers/walden.jpg', 'a cover photo'),
      ('$madeCovers/wide.png', 'a very wide image'),
      ('$madeCovers/tall.png', 'a very tall image'),
    ]) {
      r.screen = 'Adjust the photo';
      await r.push(AdjustScreen(imagePath: File(f).absolute.path));
      await r.real(800);
      await r.shot(what, data: what);
      await r.home();
    }
  }),

  Scenario('dictionary', (r) async {
    final tmp = (await r.t.runAsync(
      () => Directory.systemTemp.createTemp('review-dict'),
    ))!;
    final svc = DictionaryService(
      downloads: PackDownloads(folder: () async => Directory('${tmp.path}/p')),
      allowLive: false,
    );
    final saved = SavedWords(file: () async => File('${tmp.path}/saved.json'));
    await r.t.runAsync(() async {
      for (final w in ['harbour', 'melancholy', 'পথ', 'serendipity', oneWord]) {
        await saved.save('en', w, workTitle: s200);
      }
    });
    for (final (w, lang) in [
      ('harbour', 'en'),
      (oneWord, 'en'),
      ('পথ', 'bn'),
      ('zzzz', 'en'),
    ]) {
      r.screen = 'Dictionary';
      // presented as the app presents it: a sheet over the quote, most of the screen high
      showModalBottomSheet<void>(
        context: r.nav,
        isScrollControlled: true,
        showDragHandle: true,
        builder: (_) => FractionallySizedBox(
          heightFactor: 0.78,
          child: DictionarySheet(
            word: w,
            language: lang,
            service: svc,
            saved: saved,
            workTitle: s200,
          ),
        ),
      );
      await r.settle();
      await r.real(800);
      await r.shot(
        'looking up "${w.length > 20 ? '${w.substring(0, 20)}…' : w}"',
        data: 'a dictionary lookup (no internet)',
      );
      await r.home();
    }
    r.screen = 'Saved words';
    await r.push(SavedWordsScreen(saved: saved));
    await r.shot(
      'five saved words',
      data: 'including a 120-letter word and a Bengali word',
    );
    await r.home();
    r.screen = 'Dictionaries';
    await r.push(DictionariesScreen(service: svc));
    await r.shot('the packs', data: 'which dictionaries are on the phone');
    await r.home();
  }),

  // ---- dialogs
  Scenario('dialogs', (r) async {
    r.screen = 'What\'s new';
    showWhatsNewDialog(r.nav, hostileChangelog[1]);
    await r.settle();
    await r.shot(
      'dialog',
      data: 'a changelog with Markdown, Bengali and a 12-item section',
    );
    await dismiss(r);
    r.screen = 'Update dialog';
    showUpdateDialog(r.nav, r.harness.updates);
    await r.settle();
    await r.shot('dialog', data: 'an update check');
    await dismiss(r);
    r.screen = 'Picture viewer';
    showImageViewer(
      r.nav,
      image: Image.file(File('$fixtureCovers/ulysses.jpg')),
      title: s200,
    );
    await r.settle();
    await r.real(500);
    await r.shot(
      'a cover full screen',
      data: 'a 200-character title over a cover',
    );
    await dismiss(r);
  }),

  // ---- settings: the hub, each category, and every row in each, opened in turn
  Scenario('settings', (r) async {
    await openSettings(r);
    r.screen = 'Settings';
    await r.shot(
      'hub',
      data: 'paired as a reviewer with admin rights',
      matrix: true,
    );
    final count = find.byType(ListTile).evaluate().length;
    for (var c = 0; c < 9 && c < count; c++) {
      final title = await openSettings(r, c);
      if (title == null) break;
      r.screen = 'Settings: $title';
      await r.shot(
        'open',
        data: 'the rows of one settings group',
        matrix: c == 0,
      );
      await r.scroll(700);
      await r.shot('scrolled', data: 'the rest of the group', matrix: false);
    }
  }, hard: true),

  for (var c = 0; c < 7; c++)
    Scenario('settings rows ${c + 1}', (r) async {
      final title = await openSettings(r, c);
      if (title == null) return;
      await crawl(
        r,
        'Settings: $title',
        depth: c == 5 ? 1 : 0,
        reopen: () => openSettings(r, c),
      );
    }),

  // ---- whole-app states
  Scenario(
    'first run tour',
    (r) async {
      r.screen = 'First-run tour';
      await r.real(500);
      await r.shot('step 1', data: 'a fresh install', matrix: true);
      for (var i = 2; i <= 14; i++) {
        final next = find.textContaining(
          RegExp('^(Next|Got it|Done|Finish|পরের|পরবর্তী)'),
        );
        if (next.evaluate().isEmpty) break;
        await r.t.tap(next.first, warnIfMissed: false);
        await r.settle();
        await r.real(300);
        await r.shot('step $i', data: 'the tour', matrix: i <= 2);
      }
    },
    world: const World(fresh: true),
    hard: true,
  ),

  Scenario(
    'empty library',
    (r) async {
      r.screen = 'Home';
      await r.shot(
        'empty library',
        data: 'no works, no quotes, nothing imported',
        matrix: true,
      );
      for (var p = 0; p < 4; p++) {
        await boardsPage(r, p == 0 ? 0 : 1);
        r.screen = 'Boards page ${p + 1}';
        await r.shot('empty', data: 'an empty library', matrix: true);
      }
      await r.tab('Downloads');
      r.screen = 'Downloads tab';
      await r.shot(
        'with an empty library',
        data: 'Audiobookshelf still connected',
      );
    },
    world: const World(empty: true),
    hard: true,
  ),

  Scenario(
    'one item',
    (r) async {
      r.screen = 'Home';
      await r.shot(
        'one work, one quote',
        data: 'a library of exactly one work and one quote',
        matrix: true,
      );
      await boardsPage(r, 0);
      r.screen = 'Library (books)';
      await r.shot('one book', data: 'a library of one');
    },
    world: const World(library: Size_.one),
    hard: true,
  ),

  Scenario(
    'offline',
    (r) async {
      await r.real(800);
      r.screen = 'Home';
      await r.shot(
        'server unreachable',
        data: 'the network went away after pairing',
        matrix: true,
      );
      await boardsPage(r, 0);
      r.screen = 'Library (books)';
      await r.shot('server unreachable', data: 'offline');
      await openSettings(r);
      r.screen = 'Settings';
      await r.shot('server unreachable', data: 'offline');
      await r.sheet(
        QuoteScreen(
          store: r.lib,
          quoteId: r.seeded.quotes['dracula']!.id,
          picker: r.harness.picker,
        ),
      );
      r.screen = 'Quote page';
      await r.shot('offline', data: 'a quote while offline');
    },
    world: const World(offline: true),
    hard: true,
  ),

  Scenario('server error', (r) async {
    await r.real(800);
    r.screen = 'Home';
    await r.shot(
      'every read answers 500',
      data: 'a server that answers errors',
    );
    await openSettings(r);
    r.screen = 'Settings';
    await r.shot(
      'every read answers 500',
      data: 'a server that answers errors',
    );
    await r.sheet(PersonScreen(id: 3, name: hundredCharName, onFilter: (_) {}));
    r.screen = 'Person page';
    await r.shot('server error', data: 'the person cannot be read');
  }, world: const World(readsFail: true)),

  Scenario(
    'not paired',
    (r) async {
      r.screen = 'Home';
      await r.shot(
        'no server',
        data: 'a phone that was never paired',
        matrix: true,
      );
      await openSettings(r);
      r.screen = 'Settings';
      await r.shot('no server', data: 'no account', matrix: true);
      await crawl(r, 'Settings without a server');
    },
    world: const World(paired: false),
    hard: true,
  ),

  Scenario('old server', (r) async {
    await openSettings(r);
    r.screen = 'Settings';
    await r.shot(
      'a very old server',
      data: 'a server that names no features (capabilities missing)',
    );
    for (var c = 0; c < 6; c++) {
      final title = await openSettings(r, c);
      if (title == null) break;
      r.screen = 'Settings: $title';
      await r.shot('on a very old server', data: 'features the server lacks');
    }
  }, world: const World(oldServer: true)),

  Scenario(
    'new server long names',
    (r) async {
      await openSettings(r);
      r.screen = 'Settings';
      await r.shot(
        'long server address and user name',
        data: 'a 100-character server address and a 60-character user name',
        matrix: true,
      );
      await r.home();
      r.screen = 'Home';
      await r.shot(
        'greeting with a long user name',
        data: '60-character user name',
        matrix: true,
      );
    },
    world: const World(newServer: true, longUrl: true),
    hard: true,
  ),

  Scenario('not admin', (r) async {
    await openSettings(r);
    r.screen = 'Settings';
    await r.shot('signed in without admin rights', data: 'an ordinary reader');
  }, world: const World(admin: false)),
];
