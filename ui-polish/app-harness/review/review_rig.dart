// The review gallery's rig: boots the real app over the hostile library (review_data.dart) with every service a
// fake, draws Android's bars over it, and writes each screen as a PNG plus a line for the manifest. Temporary tooling
// for a one-off outside review; see review_gallery_test.dart for how it is run.
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:tippani/dictionary/dictionary_service.dart';
import 'package:tippani/dictionary/pack_downloads.dart';
import 'package:tippani/account/account_service.dart';
import 'package:tippani/account/preferences.dart';
import 'package:tippani/app.dart';
import 'package:tippani/app_controller.dart';
import 'package:tippani/boards/board_service.dart';
import 'package:tippani/detail/detail_frame.dart';
import 'package:tippani/harness/changelog.dart';
import 'package:tippani/harness/harness.dart';
import 'package:tippani/l10n/l10n.dart';
import 'package:tippani/listen/listen_kit.dart';
import 'package:tippani/listen/player/bookmark_pipeline.dart';
import 'package:tippani/listen/player/listen_controller.dart';
import 'package:tippani/listen/player/listen_prefs.dart';
import 'package:tippani/people/people_service.dart';
import 'package:tippani/settings/preference_scope.dart';
import 'package:tippani/settings/settings_store.dart';
import 'package:tippani/tags/tag_service.dart';
import 'package:tippani/tools/koreader_service.dart';
import 'package:tippani/tools/quote_context.dart';
import 'package:tippani/tools/work_details_source.dart';
import 'package:tippani/tools/work_edit_service.dart';
import 'package:tippani/tools/work_lookup.dart';
import 'package:tippani/tour/tour_store.dart';

import 'package:tippani/metadata/supplier_keys.dart';
import 'package:tippani/people/choices.dart';

import '../support/fake_abs.dart';
import '../support/fake_admin.dart';
import '../support/fake_koreader.dart';
import '../support/fake_checks.dart';
import '../support/fake_listen.dart';
import '../support/fake_server.dart';
import '../support/fake_tippani.dart';
import '../support/memory_library.dart';
import 'review_bars.dart';
import 'review_data.dart';
import 'review_services.dart';

/// Where the pictures go. TIPPANI_REVIEW_OUT moves them.
final outDir =
    Platform.environment['TIPPANI_REVIEW_OUT'] ?? 'build/review/gallery';

const phone = Size(412, 860);
const small = Size(360, 640);

/// One way of looking at a screen: its size, its brightness, how big the text is and in which language.
class Variant {
  const Variant(
    this.id,
    this.label,
    this.size, {
    this.dark = false,
    this.scale = 1,
    this.bn = false,
  });
  final String id, label;
  final Size size;
  final bool dark, bn;
  final double scale;
  String get sizeTag => '${size.width.toInt()}x${size.height.toInt()}';
}

const vLight = Variant('light', 'light', phone);
const vDark = Variant('dark', 'dark', phone, dark: true);
const vSmall = Variant('small', 'light, small phone', small);
const vBig = Variant(
  'bigtext',
  'dark, text 150%',
  phone,
  dark: true,
  scale: 1.5,
);
const vBn = Variant('bengali', 'light, Bengali', phone, bn: true);
const baseVariants = [vLight, vDark];
const hardVariants = [vSmall, vBig, vBn];

/// What the world is like for a scenario: how much library, which server, what the network does.
class World {
  const World({
    this.library = Size_.full,
    this.paired = true,
    this.offline = false,
    this.oldServer = false,
    this.newServer = false,
    this.longUrl = false,
    this.fresh = false,
    this.empty = false,
    this.readsFail = false,
    this.admin = true,
  });
  final Size_ library;
  final bool paired,
      offline,
      oldServer,
      newServer,
      longUrl,
      fresh,
      empty,
      readsFail,
      admin;
}

/// One line of the manifest: what a person sees in the picture.
class Shot {
  Shot(this.n, this.file, this.screen, this.state, this.variant, this.data);
  final int n;
  final String file, screen, state, data;
  final Variant variant;
}

final shots = <Shot>[];
final findings = <String>[];
/// TIPPANI_REVIEW_FROM numbers a later run after an earlier one, so both can be kept.
var counter = int.tryParse(Platform.environment['TIPPANI_REVIEW_FROM'] ?? '') ?? 0;

/// Every font the app draws with, each with the scripts it lacks merged in (make_fonts.py), so a Bengali or Arabic
/// name is drawn as letters rather than boxes; and the icon fonts as they are.
Future<void> loadFonts() async {
  Future<ByteData> b(String p) async =>
      ByteData.view((await File(p).readAsBytes()).buffer);
  const f = 'build/review/fonts';
  if (!File('$f/Inter-400.ttf').existsSync()) {
    throw StateError('run python3 test/review/make_fonts.py first');
  }
  await (FontLoader('Inter')
        ..addFont(b('$f/Inter-400.ttf'))
        ..addFont(b('$f/Inter-500.ttf'))
        ..addFont(b('$f/Inter-600.ttf'))
        ..addFont(b('$f/Inter-700.ttf')))
      .load();
  await (FontLoader('SourceSerif4')
        ..addFont(b('$f/SourceSerif4-400.ttf'))
        ..addFont(b('$f/SourceSerif4-600.ttf'))
        ..addFont(b('$f/SourceSerif4-700.ttf')))
      .load();
  await (FontLoader('Newsreader')
        ..addFont(b('$f/Newsreader-400.ttf'))
        ..addFont(b('$f/Newsreader-600.ttf')))
      .load();
  for (final fam in ['IBMPlexMono', 'monospace']) {
    await (FontLoader(fam)..addFont(b('$f/IBMPlexMono-500.ttf'))).load();
  }
  await (FontLoader(
    'Tabler',
  )..addFont(b('assets/fonts/tabler/Tabler.ttf'))).load();
  await (FontLoader(
    'TablerFilled',
  )..addFont(b('assets/fonts/tabler/TablerFilled.ttf'))).load();
  await (FontLoader(
    'NotoSerifBengali',
  )..addFont(b('assets/fonts/share/NotoSerifBengali.ttf'))).load();
  await (FontLoader(
    'NotoSerifDevanagari',
  )..addFont(b('assets/fonts/share/NotoSerifDevanagari.ttf'))).load();
  await (FontLoader(
    'Caveat',
  )..addFont(b('assets/fonts/share/Caveat.ttf'))).load();
  WidgetsApp.debugAllowBannerOverride = false;
}

/// The app, booted for one scenario under one variant.
class Rig {
  Rig(this.t, this.variant, this.world);
  final WidgetTester t;
  final Variant variant;
  final World world;
  final key = GlobalKey();

  late AppController controller;
  late SettingsStore store;
  late FakeServer server;
  late MemoryLibrary lib;
  late Seeded seeded;
  late ReviewServices fakes;
  late FakeListenBackend backend;
  late ListenKit kit;
  late FakeAbs abs;
  late Harness harness;

  /// What the reader would call the screen in front of them, for the manifest.
  String screen = 'App';

  Future<void> boot() async {
    // flutter_test draws every shadow as a black outline unless told not to
    debugDisableShadows = false;
    t.view.physicalSize = variant.size * 2;
    t.view.devicePixelRatio = 2;
    const bars = FakeViewPadding(
      top: systemBarTop * 2,
      bottom: systemBarBottom * 2,
    );
    t.view.padding = bars;
    t.view.viewPadding = bars;
    addTearDown(t.view.reset);
    t.platformDispatcher.platformBrightnessTestValue = variant.dark
        ? Brightness.dark
        : Brightness.light;
    t.platformDispatcher.textScaleFactorTestValue = variant.scale;
    addTearDown(t.platformDispatcher.clearAllTestValues);

    await t.runAsync(() async {
      SharedPreferences.setMockInitialValues({
        'server_url': world.longUrl
            ? 'https://tippani.a-very-long-subdomain-name.home.example.org:8443/apps/tippani/api-gateway/v2'
            : 'https://tippani.example.org',
      });
      store = SettingsStore(
        await SharedPreferences.getInstance(),
        MemoryTokenVault(),
      );
      server = FakeServer(
        admin: world.admin,
        revision: world.oldServer ? 1 : 15,
      );
      if (!world.oldServer) server.features.addAll(allFeatures);
      server.username = world.newServer
          ? 'alexandria.the.librarian.with.a.very.long.username@example.org'
          : 'reviewer';
      seedServer(server, variant.bn, world);
      if (!world.oldServer) {
        final savedKeys = <String, String>{
          'tmdb_key': '0123456789abcdef0123456789abcdef',
          'google_books_key': 'AIzaSy-a-key-saved-on-the-server',
          'amazon_domain': 'amazon.co.uk',
          'amazon_cookie': 'session-id=131-0000000-0000000; a cookie long enough to run off any phone there is',
        };
        server.extra = (req, path) async {
          if (path == '/admin/metadata-keys/values') {
            return server.json({
              for (final f in SupplierField.texts) f: savedKeys[f] ?? '',
              'google_scrape': false,
              'default': {'tvdb_key': 'built-in'},
            });
          }
          if (path == '/admin/metadata-keys') return server.json({'ok': true});
          // a book's own details, for the form that edits them (work 77 is the scenario's)
          if (path == '/books/77') {
            return server.json({
              'id': 77,
              'title': 'Dracula',
              'description': 'Jonathan Harker travels to Transylvania to help a count buy a house in London. ' * 4,
              'genres': ['Gothic', 'Horror', 'Epistolary novel'],
              'series': 'A series with a long name that runs to the edge',
              'series_index': 2.5,
              'publisher': 'Archibald Constable and Company',
              'subtitle': 'Or, the Un-Dead',
              'pages': 418,
              'isbn': '9780141439846',
              'links': 'https://en.wikipedia.org/wiki/Dracula\nhttps://openlibrary.org/works/OL85892W',
            });
          }
          return null;
        };
        server.keepsChoices();
        for (final (id, name, kind) in [
          (40, 'Bhagat Singh', 'speaker'),
          (41, hundredCharName, 'author'),
          (42, 'Mercury', 'studio'),
        ]) {
          server.choices[id] = {
            'id': id,
            'name': name,
            'kind': kind,
            'state': 'waiting',
            'person_id': 0,
            'works': [
              {'kind': 'quote', 'id': 1, 'title': '', 'media_type': '', 'role': kind, 'cover': '', 'quotes': 1, 'quote': 'They may kill me, but they cannot kill my ideas.'},
            ],
            'options': [
              for (var o = 1; o <= 3; o++)
                {'id': o, 'name': name, 'born': '19${o}7', 'died': '', 'founded': '', 'about': 'Namesake number $o', 'image': '', 'signature': '', 'works': ['A work'], 'works_total': o, 'sources': ['wikidata']},
            ],
            'link_kinds': ['wikipedia', 'wikidata'],
          };
        }
      }
      controller = AppController(store, clientFactory: server.factory);
      await controller.load();
      if (world.paired) {
        await controller.pair('ABCD2345', 'Pixel 9 Pro XL (the review phone)');
        await controller.refresh();
      }
      lib = MemoryLibrary(clock: DateTime.now);
      seeded = await seedHostile(
        lib,
        size: world.empty ? Size_.empty : world.library,
      );
      fakes = ReviewServices.make(empty: world.empty);
      backend = FakeListenBackend();
      abs = FakeAbs();
      hostileAbs(abs);
      final connected = await connectedAbs(abs, account: 'phone');
      final player = ListenController(backend);
      kit = ListenKit(
        abs: connected.account,
        player: player,
        prefs: ListenPrefs(scope: PreferenceScope(), player: player),
        bookmarks: BookmarkPipeline(
          player: player,
          library: lib,
          absClient: connected.account.client,
        ),
      );
      await kit.prefs.load();
      backend.bookmarkList = hostileBookmarks();
      backend.downloadList = hostileDownloads();
      await player.refreshBookmarks();
      await player.refreshDownloads();
      if (world.offline) server.unreachable = true;
      if (world.readsFail) server.refuseReadsWith = 500;
      final l10n = L10n(deviceLanguage: variant.bn ? 'bn' : 'en')
        ..use(variant.bn ? 'bn' : 'en');
      Tr.current = l10n;
      // the app's own dictionary, as main() sets it: Settings' doors open Dictionaries with no service of their own
      DictionaryService.instance ??= DictionaryService(
        downloads: PackDownloads(folder: () async => Directory('${Directory.systemTemp.path}/review-packs')),
        allowLive: false,
      );
      harness = Harness.fake(
        store,
        controller: controller,
        library: lib,
        covers: ReviewCovers(),
        imports: fakes.imports,
        checks: fakes.checks,
        importPicker: FakePicker(),
        prefs: PairedPreferences(controller, store),
        l10n: l10n,
        account: PairedAccount(controller),
        contextRules: PairedContextRules(controller),
        peopleService: PairedPeopleService(controller),
        metadata: fakes.metadata,
        koreader: PairedKoreader(controller),
        sources: fakes.sources,
        peopleConsole: fakes.console,
        admin: world.admin ? fakes.admin : null,
        quiz: fakes.quiz,
        details: PairedWorkDetails(controller),
        workEdit: PairedWorkEdit(controller),
        contexts: PairedQuoteContext(controller),
        anthologies: fakes.anthologies,
        tools: fakes.tools,
        tags: PairedTagService(controller),
        lookup: PairedWorkLookup(controller),
        boards: ServerBoards(controller, lib),
        tour: const TourStore(),
        listen: kit,
        choices: ServerChoices(controller),
        keys: SupplierKeys(
          controller,
          MemoryKeyVault()
            ..text = world.fresh
                ? ''
                : '{"own":{"google_books_key":"AIzaSy-a-key-typed-on-this-phone","tmdb_key":"0123456789abcdef0123456789abcdef","amazon_domain":"amazon.co.uk"}}',
        ),
        koreaderOpener: FakeKoreaderOpener(),
        serverFiles: FakeServerFiles(),
        changelog: hostileChangelog,
        freshInstall: world.fresh,
      );
      if (variant.bn) {
        // the bundled Bengali words are read from the assets as the app opens
        await Future<void>.delayed(const Duration(milliseconds: 300));
      }
    });
    // a fresh launch: the bar's ink is the system's for the theme until the app asks for something else
    SystemChrome.setSystemUIOverlayStyle(
      variant.dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
    );
    await t.pumpWidget(
      RepaintBoundary(
        key: key,
        child: ReviewBars(
          // the phone's clock agrees with the app's greeting, which reads the real time
          time:
              '${DateTime.now().hour}:${DateTime.now().minute.toString().padLeft(2, '0')}',
          ink: barInk..value = variant.dark,
          child: TippaniApp(controller: controller, harness: harness),
        ),
      ),
    );
    await settle();
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await settle();
  }

  // ------------------------------------------------------------------ moving about

  Future<void> settle([int seconds = 4]) async {
    try {
      await t.pumpAndSettle(
        const Duration(milliseconds: 100),
        EnginePhase.sendSemanticsUpdate,
        Duration(seconds: seconds),
      );
    } on Object {
      // a spinner that never stops: a few more frames and take what is there
      for (var i = 0; i < 5; i++) {
        await t.pump(const Duration(milliseconds: 200));
      }
    }
  }

  /// Lets real time pass (a file read, an image decode) and draws what arrived.
  Future<void> real([int ms = 300]) async {
    await t.runAsync(() => Future<void>.delayed(Duration(milliseconds: ms)));
    await settle(2);
  }

  BuildContext get nav => t.element(find.byType(Shell, skipOffstage: false));

  /// Opens [screen] the way the app would, on top of what is there.
  Future<void> push(Widget screen) async {
    Navigator.of(nav).push(MaterialPageRoute<void>(builder: (_) => screen));
    await settle();
    await real();
  }

  /// Opens [screen] as the app opens a work, a quote or a person: in the detail sheet.
  Future<void> sheet(Widget screen) async {
    showDetailSheet<void>(nav, (_) => screen);
    await settle();
    await real();
  }

  /// Back to the tabs, closing everything over them.
  Future<void> home() async {
    Navigator.of(nav).popUntil((r) => r.isFirst);
    await settle();
  }

  Future<void> back() async {
    final n = Navigator.of(t.element(find.byType(Navigator).last));
    n.maybePop();
    await settle();
  }

  /// Taps the text [label] (the first, or the [index]th, that is on screen). Returns false and notes it when there is
  /// none, so a scenario goes on with what it can reach.
  Future<bool> tap(
    String label, {
    int index = 0,
    bool contains = false,
    bool quiet = false,
  }) async {
    var f = contains ? find.textContaining(label) : find.text(label);
    if (f.evaluate().isEmpty) {
      f = find.bySemanticsLabel(RegExp(RegExp.escape(label)));
    }
    if (f.evaluate().length <= index) {
      // scroll the first scrollable looking for it
      final s = find.byType(Scrollable);
      if (s.evaluate().isNotEmpty) {
        try {
          await t.scrollUntilVisible(
            contains ? find.textContaining(label) : find.text(label),
            300,
            scrollable: s.first,
            maxScrolls: 15,
          );
          f = contains ? find.textContaining(label) : find.text(label);
        } on Object {
          // not there
        }
      }
    }
    if (f.evaluate().length <= index) {
      if (!quiet) note('could not find "$label" on $screen');
      return false;
    }
    final target = f.at(index);
    try {
      await t.ensureVisible(target);
      await settle(1);
      await t.tap(target, warnIfMissed: false);
    } on Object catch (e) {
      note(
        'tapping "$label" on $screen failed: ${e.toString().split('\n').first}',
      );
      return false;
    }
    await settle();
    await real(150);
    return true;
  }

  Future<bool> tapIcon(IconData icon, {int index = 0}) async {
    final f = find.byIcon(icon);
    if (f.evaluate().length <= index) {
      note('could not find an icon ${icon.codePoint} on $screen');
      return false;
    }
    await t.tap(f.at(index), warnIfMissed: false);
    await settle();
    await real(150);
    return true;
  }

  Future<void> tapAt(Offset o) async {
    await t.tapAt(o);
    await settle();
  }

  Future<void> longPress(String label) async {
    final f = find.text(label);
    if (f.evaluate().isEmpty)
      return note('could not long-press "$label" on $screen');
    await t.longPress(f.first, warnIfMissed: false);
    await settle();
  }

  Future<void> scroll(double dy, {Offset from = const Offset(206, 480)}) async {
    final y = from.dy.clamp(120.0, variant.size.height - 140);
    await t.dragFrom(Offset(from.dx, y), Offset(0, -dy));
    await settle();
  }

  Future<void> type(String text, {int field = 0}) async {
    final f = find.byType(EditableText);
    if (f.evaluate().length <= field)
      return note('no text field $field on $screen');
    await t.enterText(f.at(field), text);
    await settle();
  }

  Future<void> tab(String label) async {
    final f = find.descendant(
      of: find.byType(NavigationBar),
      matching: find.text(label),
    );
    if (f.evaluate().isEmpty) {
      // labels may be hidden when they do not fit: tap the destination by position instead
      final dests = find.byType(NavigationDestination);
      final names = {'Home': 0, 'Boards': 1, 'Downloads': 2, 'Settings': 3};
      final i = names[label];
      if (i != null && dests.evaluate().length > i) {
        await t.tap(dests.at(i));
        await settle();
        await real();
        return;
      }
      return note('no tab "$label"');
    }
    await t.tap(f.first);
    await settle();
    await real();
  }

  void note(String s) {
    findings.add('[$screen / ${variant.id}] $s');
  }

  // ------------------------------------------------------------------ pictures

  /// Takes the picture. [state] says what is on it, [data] what dummy data it shows. In the extra variants (small,
  /// big text, Bengali) only pictures marked [matrix] are taken.
  final _darkScreens = <String>{};

  /// The status bar's ink: light (true) or dark.
  final barInk = ValueNotifier<bool>(true);

  Future<void> shot(
    String state, {
    String data = '',
    bool matrix = false,
    String? as,
  }) async {
    if (hardVariants.contains(variant) && !matrix) return;
    // The extra variants show only the top of a screen; what lies further down is shown in light.
    if (variant != vLight && state.contains('scrolled')) return;
    if (as != null) screen = as;
    // Dark shows each screen once per scenario, plus the pictures every variant takes, to keep the gallery reviewable.
    if (variant == vDark && !matrix && !_darkScreens.add(screen)) return;
    final slow = Platform.environment.containsKey('TIPPANI_REVIEW_SLOW');
    for (var i = 0; i < (slow ? 20 : 4); i++) {
      await t.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 150)),
      );
      await t.pump(Duration(milliseconds: slow ? 200 : 50));
    }
    // the ink the app last asked for, as Android would draw it; the theme's when it never asked
    final asked = SystemChrome.latestStyle?.statusBarIconBrightness;
    barInk.value = asked == null ? variant.dark : asked == Brightness.light;
    await t.pump();
    // which screens are on this picture, for the coverage check
    final kinds = RegExp(r'^_?[A-Z]\w*(Screen|Sheet|Page|Tab|Dialog)(<|$)');
    File('build/review/seen.txt')
      ..createSync(recursive: true)
      ..writeAsStringSync(
        '${t.allWidgets.map((w) => w.runtimeType.toString()).where(kinds.hasMatch).toSet().join('\n')}\n',
        mode: FileMode.append,
      );
    final n = ++counter;
    final slug = '${_slug(screen)}-${_slug(state)}';
    final name =
        '${n.toString().padLeft(4, '0')}-$slug-${variant.id}-${variant.sizeTag}.png';
    final boundary = t.renderObject<RenderRepaintBoundary>(find.byKey(key));
    Uint8List? bytes;
    for (final ratio in [2.0, 1.6, 1.3, 1.0]) {
      final image = (await t.runAsync(
        () => boundary.toImage(pixelRatio: ratio),
      ))!;
      final data = (await t.runAsync(
        () => image.toByteData(format: ui.ImageByteFormat.png),
      ))!;
      bytes = data.buffer.asUint8List();
      image.dispose();
      if (bytes.length <= 400 * 1024) break;
    }
    File('$outDir/$name')
      ..createSync(recursive: true)
      ..writeAsBytesSync(bytes!);
    shots.add(Shot(n, name, screen, state, variant, data));
    _manifestLine(shots.last);
  }

  static String _slug(String s) {
    final x = s
        .toLowerCase()
        .replaceAll(RegExp(r'[^a-z0-9]+'), '-')
        .replaceAll(RegExp(r'^-+|-+$'), '');
    return x.length > 40 ? x.substring(0, 40) : x;
  }
}

/// Every feature a newest server names.
const allFeatures = [
  'metadata-key-values',
  'anthology-entry-display',
  'anthology-poster',
  'cover-thumbnails',
  'ratings',
  'staged-text-edit',
  'voice-source',
  'quote_vocab',
  'quotes_fts',
  'work_vocab',
  'quote-audio-time',
  'grimmory-files',
  'grimmory-sync',
  'grimmory-database',
  'abs-gateway',
  'koreader-shelf',
  'koreader-setup',
  'kosync',
  'speech-models',
  'translate',
];

void _manifestLine(Shot s) {
  final f = File('build/review/manifest.tsv')..createSync(recursive: true);
  f.writeAsStringSync(
    '${s.n.toString().padLeft(4, '0')}\t${s.screen}\t${s.state}\t${s.variant.label}\t${s.variant.size.width.toInt()}×${s.variant.size.height.toInt()}\t${s.data}\n',
    mode: FileMode.append,
  );
}

/// The changelog the What's new screen reads: long, odd and in two languages.
final hostileChangelog = <ChangelogEntry>[
  ChangelogEntry(
    version: 'Unreleased',
    date: null,
    sections: {
      'Added': [
        'A line that is long enough to wrap three times on a phone, because changelog bullets are written by people who do not count characters, and this one goes on.',
      ],
    },
  ),
  ChangelogEntry(
    version: '9.99.999',
    date: '2999-12-31',
    sections: {
      'Added': [
        '**Markdown** in a bullet, `code`, and a [link](https://example.com).',
        'বাংলায় একটি পরিবর্তন।',
      ],
      'Fixed': [for (var i = 1; i <= 12; i++) 'Fix number $i.'],
      'A section name nobody expected': ['Odd section.'],
    },
  ),
  const ChangelogEntry(version: '0.0.1', date: '1970-01-01', sections: {}),
];
