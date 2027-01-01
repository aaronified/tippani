// What the app gained after the first gallery (2026-12-22): the Settings redesign and its search, the one date wheel,
// choosing a person among namesakes, attaching a loose quote to a work, and the suppliers' keys. Also the screens the
// first gallery reached only through a crawl that no longer finds them.
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:tippani/people/choices.dart';
import 'package:tippani/screens/attach_quote_screen.dart';
import 'package:tippani/screens/checks_screen.dart';
import 'package:tippani/screens/choose_person_screen.dart';
import 'package:tippani/screens/conflicts_screen.dart';
import 'package:tippani/screens/connect_screen.dart';
import 'package:tippani/screens/devices_screen.dart';
import 'package:tippani/screens/dictionaries_screen.dart';
import 'package:tippani/screens/listen/listen_settings_screen.dart';
import 'package:tippani/screens/materials_screen.dart';
import 'package:tippani/screens/pair_screen.dart';
import 'package:tippani/screens/prefs_screens.dart';
import 'package:tippani/screens/quote_form_screen.dart';
import 'package:tippani/screens/read_aloud_settings_screen.dart';
import 'package:tippani/screens/settings/catalogue.dart';
import 'package:tippani/screens/settings/clips_page.dart';
import 'package:tippani/screens/settings/connections_page.dart';
import 'package:tippani/screens/settings/help_page.dart';
import 'package:tippani/screens/settings/library_page.dart';
import 'package:tippani/screens/settings/look_page.dart';
import 'package:tippani/screens/settings/reading_page.dart';
import 'package:tippani/screens/settings/server_page.dart';
import 'package:tippani/screens/settings/settings_doors.dart';
import 'package:tippani/screens/supplier_keys_screen.dart';
import 'package:tippani/screens/sync_screen.dart';
import 'package:tippani/screens/work_details_form_screen.dart';
import 'package:tippani/screens/work_form_screen.dart';
import 'package:tippani/harness/server_log_screen.dart';
import 'package:tippani/sync/auto_sync.dart';
import 'package:tippani/sync/fingerprint.dart';
import 'package:tippani/sync/pull_sync.dart';
import 'package:tippani/api/server_call.dart';
import 'package:tippani/widgets/app_chip.dart';
import 'package:tippani/widgets/choosable.dart';
import 'package:tippani/theme/tabler.dart';

import 'review_data.dart';
import 'review_rig.dart';
import 'review_scenarios.dart';

SettingsDoors doorsOf(Rig r) =>
    SettingsDoors(controller: r.controller, harness: r.harness);

/// The pages under Settings, each as its door builds it.
List<(String, Widget Function(Rig))> settingsPages = [
  ('Settings: Library tools', (r) => LibraryToolsPage(doors: doorsOf(r))),
  ('Settings: Listening', (r) => ListenSettingsScreen(kit: r.kit)),
  ('Settings: Reading and review', (r) => ReadingReviewPage(doors: doorsOf(r))),
  ('Settings: Look and language', (r) => LookPage(doors: doorsOf(r))),
  ('Settings: Connections', (r) => ConnectionsPage(doors: doorsOf(r))),
  ('Settings: Server and sync', (r) => ServerSyncPage(doors: doorsOf(r))),
  ('Settings: Disconnect', (r) => DisconnectPage(doors: doorsOf(r))),
  ('Settings: Account and alerts', (r) => doorsOf(r).accountScreen()),
  ('Settings: Backup, updates and help', (r) => BackupHelpPage(doors: doorsOf(r))),
  ('Settings: Server admin', (r) => doorsOf(r).adminScreen()),
  ('Settings: Bookmarks and clips', (r) => ClipsPage(kit: r.kit, controller: r.controller)),
  ('Settings: Read aloud', (r) => const ReadAloudSettingsScreen()),
  ('Settings: Dictionaries', (r) => const DictionariesScreen()),
  ('Settings: Typefaces', (r) => const TypefacesScreen()),
  ('Settings: Names in credits', (r) => const CreditNamesScreen()),
  ('Settings: Materials', (r) => const MaterialsScreen(paired: true)),
  ('Settings: Devices', (r) => DevicesScreen(controller: r.controller)),
  ('Settings: What waits to sync', (r) => SyncScreen(sync: r.harness.sync!)),
  ('Settings: Server log', (r) => ServerLogScreen(controller: r.controller)),
  ('Settings: Connect', (r) => ConnectScreen(controller: r.controller)),
  ('Settings: Pair', (r) => PairScreen(controller: r.controller)),
  (
    'Settings: Source keys',
    (r) => SupplierKeysScreen(keys: r.harness.keys!, controller: r.controller),
  ),
];

/// A question as the chooser draws it.
Choice question({
  String kind = 'speaker',
  String state = 'waiting',
  bool long = false,
  bool filled = false,
  bool company = false,
}) => Choice(
  key: (id: 40, onPhone: false),
  name: long ? hundredCharName : (company ? 'Mercury' : 'Bhagat Singh'),
  kind: company ? 'studio' : kind,
  state: state,
  personId: 5,
  filled: filled,
  replaces: filled,
  linkKinds: const ['wikipedia', 'wikidata', 'openlibrary', 'tmdb'],
  works: [
    const ChoiceWork(
      kind: 'quote',
      id: 1,
      title: '',
      role: 'speaker',
      quotes: 1,
      quote:
          'They may kill me, but they cannot kill my ideas. They can crush my body, but they will not be able to crush my spirit.',
    ),
    ChoiceWork(
      kind: 'book',
      id: 2,
      title: long ? s200 : 'Why I Am an Atheist',
      role: 'author',
      quotes: 12,
    ),
    const ChoiceWork(
      kind: 'movie',
      id: 3,
      title: 'পথের পাঁচালী',
      mediaType: 'movie',
      role: 'actor',
      quotes: 1204,
    ),
    const ChoiceWork(kind: 'book', id: 4, title: 'The Jail Notebook', role: 'author', quotes: 3),
    const ChoiceWork(kind: 'book', id: 5, title: 'Letters', role: 'author', quotes: 1),
  ],
  options: state == 'none'
      ? const []
      : [
          ChoiceOption(
            id: 1,
            name: long ? hundredCharName : 'Bhagat Singh',
            born: company ? '' : '1907',
            died: company ? '' : '1931',
            founded: company ? '1994' : '',
            about: company
                ? 'Video game developer'
                : 'Indian revolutionary and socialist, hanged at twenty-three; his writings from jail were printed after his death and are read in a dozen languages',
            works: const ['Why I Am an Atheist', 'The Jail Notebook and Other Writings', 'Letters to my Father'],
            worksTotal: 12,
            sources: const ['wikipedia', 'openlibrary'],
          ),
          const ChoiceOption(
            id: 2,
            name: 'Bhagat Singh',
            born: '1948',
            about: 'Indian actor',
            sources: ['wikidata'],
          ),
          const ChoiceOption(id: 3, name: 'ভগৎ সিং', about: '', sources: ['tmdb'], works: ['Shaheed'], worksTotal: 1),
          if (long)
            for (var i = 4; i < 9; i++)
              ChoiceOption(id: i, name: 'Bhagat Singh', born: '19${i}0', about: 'Namesake number $i', sources: const ['wikidata']),
        ],
);

class _Conflicts extends ChangeNotifier implements AutoSync {
  @override
  List<SyncConflict> get conflicts => [
    SyncConflict(
      isWork: true,
      localId: 1,
      realm: Realm.book,
      serverId: 1,
      title: s200,
      diffs: const [
        FieldDiff('Title', 'The Extraordinarily Long Chronicle', 'The Extraordinarily Long and Winding Chronicle of a Title That Never Ends'),
        FieldDiff('Year', '1897', '1898'),
        FieldDiff('Author', '', sixAuthors),
      ],
      serverFields: const {},
      serverRow: const {},
    ),
    const SyncConflict(
      isWork: false,
      localId: 2,
      realm: Realm.screen,
      serverId: 2,
      title: 'আমি চঞ্চল হে, আমি সুদূরের পিয়াসী',
      diffs: [FieldDiff('Note', 'mine', 'theirs, and rather longer than mine, running to a second line on any phone')],
      serverFields: {},
      serverRow: {},
    ),
  ];

  @override
  dynamic noSuchMethod(Invocation invocation) => null;
}

Future<void> _open(Rig r, String name, Widget w, {int scrolls = 2, bool matrix = true, String data = ''}) async {
  r.screen = name;
  await r.push(w);
  await r.real(400);
  await r.shot('open', data: data, matrix: matrix);
  for (var i = 1; i <= scrolls; i++) {
    final before = r.t.getTopLeft(find.byType(Text).last);
    await r.scroll(650);
    if (r.t.getTopLeft(find.byType(Text).last) == before) break;
    await r.shot('scrolled $i', data: data);
  }
}

Future<void> _chooser(Rig r, String state, Future<Choice?> Function() load, {String name = 'Bhagat Singh', bool matrix = false, int scrolls = 2}) async {
  r.screen = 'Which person is it';
  Navigator.of(r.nav, rootNavigator: true).push(
    MaterialPageRoute<void>(
      fullscreenDialog: true,
      builder: (_) => ChoosePersonScreen(choices: r.harness.choices!, name: name, load: load),
    ),
  );
  await r.settle();
  await r.real(400);
  await r.shot(state, data: 'a name several people share', matrix: matrix);
  for (var i = 1; i <= scrolls; i++) {
    await r.scroll(600);
    await r.shot('$state scrolled $i', data: 'further down');
  }
}

final newScenarios = <Scenario>[
  Scenario('settings hub', (r) async {
    await openSettings(r);
    r.screen = 'Settings';
    await r.shot('hub', data: 'paired as an admin, 1,234 imports waiting', matrix: true);
    await r.scroll(600);
    await r.shot('hub scrolled 1', data: 'the rest of the hub', matrix: true);
    await r.scroll(-900);
    // the search
    final field = find.byType(EditableText);
    if (field.evaluate().isEmpty) return r.note('no search field on Settings');
    await r.t.tap(field.first);
    await r.settle();
    await r.real(600);
    await r.shot('search opened', data: 'the problems offered before anything is typed', matrix: true);
    for (final words in ['text', 'sync', 'password', 'zzzzqqq', 'বই', 'my car forgets where I was']) {
      await r.t.enterText(field.first, words);
      await r.settle();
      await r.real(600);
      await r.shot('search for $words', data: 'what Settings finds', matrix: words == 'sync');
    }
    final clear = find.byIcon(Ti.x);
    if (clear.evaluate().isNotEmpty) {
      await r.t.tap(clear.first);
      await r.settle();
    }
    // the chips of problems
    await r.t.tap(field.first);
    await r.settle();
    await r.real(400);
    final chips = find.byType(AppChip);
    if (chips.evaluate().isNotEmpty) {
      await r.t.tap(chips.first);
      await r.settle();
      await r.real(600);
      await r.shot('a problem pressed', data: 'the first problem chip');
    }
  }, hard: true),

  for (var i = 0; i < settingsPages.length; i++)
    Scenario('settings page ${i + 1} ${settingsPages[i].$1}', (r) async {
      final (name, build) = settingsPages[i];
      await _open(r, name, build(r), scrolls: 4, data: 'paired as an admin');
      if (r.variant.id != 'light') return;
      await r.home();
      await r.push(build(r));
      await crawl(r, name, depth: 0, reopen: () async {
        await r.home();
        await r.push(build(r));
      });
    }, hard: i < 11),

  Scenario('settings everything found', (r) async {
    // every entry the search can find, opened the way the search opens it: the row asked for is lit
    if (r.variant.id != 'light') return;
    await openSettings(r);
    final ctx = r.t.element(find.byType(ListView).first);
    final entries = settingsCatalogue(doorsOf(r), ctx);
    final faces = <String>{};
    for (final e in entries) {
      try {
        await openSettings(r);
        final c = r.t.element(find.byType(ListView).first);
        e.open(c);
        await r.settle(2);
        await r.real(500);
        final face = r.t.widgetList<Text>(find.byType(Text)).map((t) => t.data ?? '').join('|');
        if (!faces.add(face)) continue;
        r.screen = 'Settings found: ${e.id}';
        await r.shot('opened', data: 'as the Settings search opens it, its row lit');
      } on Object catch (x) {
        r.note('opening the setting ${e.id}: ${'$x'.split('\n').first}');
        r.t.takeException();
      }
    }
  }),

  Scenario('settings not paired pages', (r) async {
    for (final i in [0, 4, 5, 8, 21]) {
      final (name, build) = settingsPages[i];
      await _open(r, '$name (not paired)', build(r), scrolls: 2, data: 'a server address and no pairing');
      await r.home();
    }
    r.screen = 'Settings: Connect (typed)';
    await r.push(ConnectScreen(controller: r.controller));
    await r.type('not a url at all');
    await r.shot('a bad address typed', data: 'keyboard closed');
    await r.home();
  }, world: const World(paired: false), hard: true),

  Scenario('settings not admin pages', (r) async {
    for (final i in [0, 4, 5, 7, 8, 21]) {
      final (name, build) = settingsPages[i];
      await _open(r, '$name (not admin)', build(r), scrolls: 2, data: 'paired as an ordinary reader', matrix: false);
      await r.home();
    }
  }, world: const World(admin: false)),

  Scenario('settings offline pages', (r) async {
    for (final i in [0, 4, 5, 8, 9, 16, 18, 21]) {
      final (name, build) = settingsPages[i];
      await _open(r, '$name (offline)', build(r), scrolls: 1, data: 'paired, the server does not answer', matrix: false);
      await r.home();
    }
  }, world: const World(offline: true)),

  Scenario('sync conflicts', (r) async {
    await _open(r, 'Sync conflicts', ConflictsScreen(auto: r.harness.auto!), data: 'nothing to settle');
    await r.home();
    await _open(r, 'Sync conflicts', ConflictsScreen(auto: _Conflicts()), data: 'a work and a quote changed on both sides');
    await r.tap('Keep the phone\'s for all', quiet: true);
    await r.shot('asked about all', data: 'the confirmation');
  }, hard: true),

  Scenario('which person', (r) async {
    await _chooser(r, 'three namesakes', () async => question(), matrix: true);
    // choosing arms the tick
    await r.home();
    await _chooser(r, 'three namesakes, top', () async => question(), scrolls: 0);
    final radios = find.byType(ChoosableCard);
    if (radios.evaluate().isNotEmpty) {
      await r.t.tap(radios.first, warnIfMissed: false);
      await r.settle();
      await r.shot('one chosen', data: 'the first namesake pressed');
    }
    await r.tap('Bhagat Singh', index: 1, quiet: true);
    await r.shot('after pressing a name', data: 'the first option pressed by its name');
    await r.home();
    await _chooser(r, 'a record that already holds facts', () async => question(filled: true), scrolls: 3);
    await r.home();
    await _chooser(r, 'long names and eight namesakes', () async => question(long: true), name: hundredCharName, matrix: true, scrolls: 4);
    await r.home();
    await _chooser(r, 'a company', () async => question(company: true), name: 'Mercury');
    await r.home();
    await _chooser(r, 'nobody to offer', () async => question(state: 'none'), scrolls: 1);
    await r.home();
    await _chooser(r, 'the question is gone', () async => null, scrolls: 0);
    await r.home();
    await _chooser(r, 'the question could not be read', () async => throw const ServerException('The server did not answer: 503 Service Unavailable'), scrolls: 0);
    await r.home();
    await _chooser(r, 'still asking', () => Completer<Choice?>().future, scrolls: 0);
    await r.home();
    // where the questions wait
    r.screen = 'Imports and checks: People';
    await r.push(
      ChecksScreen(
        imports: r.harness.imports,
        checks: r.harness.checks,
        library: r.lib,
        picker: r.harness.importPicker,
        auto: r.harness.auto,
        initialTab: ChecksTab.people,
      ),
    );
    await r.real(500);
    await r.shot('names waiting', data: 'three questions on the server', matrix: true);
    if (await r.tap('Bhagat Singh', quiet: true)) {
      await r.real(500);
      await r.shot('a name opened', data: 'the chooser, from the list');
    }
  }, hard: true),

  Scenario('attach a quote', (r) async {
    final q = r.seeded.quotes['standalone-bare']!;
    final full = r.seeded.quotes['kind-speech'] ?? r.seeded.quotes['kind-none']!;
    for (final (what, quote) in [('a bare loose quote', q), ('a loose quote with every field', full)]) {
      r.screen = 'Attach to a work';
      Navigator.of(r.nav, rootNavigator: true).push(
        MaterialPageRoute<void>(
          fullscreenDialog: true,
          builder: (_) => AttachQuoteScreen(attach: r.harness.attach!, store: r.lib, quote: quote),
        ),
      );
      await r.settle();
      await r.real(500);
      await r.shot(what, data: 'the whole library to choose from', matrix: quote == q);
      await r.scroll(600);
      await r.shot('$what scrolled', data: 'further down');
      final field = find.byType(EditableText);
      if (field.evaluate().isNotEmpty) {
        await r.t.enterText(field.first, 'dracula');
        await r.settle();
        await r.real(300);
        await r.shot('$what, searched', data: 'dracula typed');
        final hit = find.textContaining('Dracula');
        if (hit.evaluate().length > 1) {
          await r.t.tap(hit.at(1), warnIfMissed: false);
          await r.settle();
          await r.real(300);
          await r.shot('$what, a work chosen', data: 'what will be kept and what goes to the note', matrix: quote == full);
          await r.scroll(500);
          await r.shot('$what, a work chosen scrolled', data: 'further down');
        }
        await r.t.enterText(field.first, 'zzzzqqq');
        await r.settle();
        await r.shot('$what, nothing found', data: 'no work matches');
      }
      await r.home();
    }
    // the door to it: a loose quote's form
    r.screen = 'Edit quote form';
    await r.push(QuoteFormScreen(store: r.lib, quote: q, picker: r.harness.picker));
    await r.shot('a loose quote', data: 'where Attach to a work is offered');
    await r.scroll(700);
    await r.shot('a loose quote scrolled 1', data: 'further down');
  }, hard: true),

  Scenario('source keys', (r) async {
    await _open(r, 'Source keys', SupplierKeysScreen(keys: r.harness.keys!, controller: r.controller), scrolls: 3, data: 'an admin, some keys saved');
    if (r.variant.id != 'light') return;
    await r.home();
    await r.push(SupplierKeysScreen(keys: r.harness.keys!, controller: r.controller));
    await crawl(r, 'Source keys');
  }, hard: true),

  Scenario('date wheel', (r) async {
    r.screen = 'Date wheel';
    await r.push(WorkFormScreen(store: r.lib, work: r.seeded.works['dracula-1897'], lookup: r.harness.lookup));
    if (!await r.tapIcon(Ti.calendar)) return;
    await r.real(300);
    await r.shot('a work\'s date', data: 'opened from the work form, a year only', matrix: true);
    for (final label in ['BCE', 'Circa', 'Month', 'Day']) {
      if (await r.tap(label, quiet: true)) {
        await r.shot('after pressing $label', data: 'a switch of the wheel');
      }
    }
    await r.home();
    await r.push(QuoteFormScreen(store: r.lib, quote: r.seeded.quotes['kind-speech'] ?? r.seeded.quotes['kind-none']));
    await r.scroll(500);
    if (await r.tapIcon(Ti.calendar)) {
      await r.real(300);
      await r.shot('a quote\'s occasion', data: 'opened from the quote form, a year and month held', matrix: true);
    }
    await r.home();
    r.screen = 'Date field';
    await r.push(WorkFormScreen(store: r.lib, work: r.seeded.works['dracula-1897'], lookup: r.harness.lookup));
    final dates = find.byWidgetPredicate((w) => w is EditableText && w.keyboardType == TextInputType.datetime);
    if (dates.evaluate().isNotEmpty) {
      await r.t.ensureVisible(dates.first);
      for (final typed in ['31 2 1897', '1897-05-26', 'May 1897', 'sometime']) {
        await r.t.enterText(dates.first, typed);
        await r.settle();
        await r.shot('typed $typed', data: 'what the field says of what was typed');
      }
    }
  }, hard: true),

  Scenario('work details form', (r) async {
    await _open(r, 'Edit a work\'s details', WorkDetailsFormScreen(work: r.seeded.works['dracula-1897']!.withServerId(77), service: r.harness.workEdit!), scrolls: 4);
  }, hard: true),

  Scenario('missing details', (r) async {
    r.screen = 'Missing details';
    await openSettings(r);
    doorsOf(r).missingDetails(r.t.element(find.byType(ListView).first));
    await r.settle();
    await r.real(600);
    await r.shot('open', data: 'as an admin', matrix: true);
    for (var i = 1; i <= 4; i++) {
      await r.scroll(650);
      await r.shot('scrolled $i', data: 'further down');
    }
    if (r.variant.id != 'light') return;
    for (final label in ['Find dates', 'Find', 'Start']) {
      if (await r.tap(label, quiet: true)) {
        await r.real(600);
        await r.shot('after pressing $label', data: 'the date sweep');
      }
    }
  }, hard: true),
];
