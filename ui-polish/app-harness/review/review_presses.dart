// The screens the hand-written scenarios never reach. Each is pushed, photographed, and then every control on it is
// pressed; whatever opens (a dialog, a sheet, a menu, a further screen) is photographed once.
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:tippani/harness/backup_screen.dart';
import 'package:tippani/harness/changelog_screen.dart';
import 'package:tippani/harness/log_screen.dart';
import 'package:tippani/metadata/metadata_service.dart';
import 'package:tippani/people/frame_dialog.dart';
import 'package:tippani/screens/account_screen.dart';
import 'package:tippani/screens/admin_backup_screen.dart';
import 'package:tippani/screens/admin_folders_screen.dart';
import 'package:tippani/screens/admin_jobs_screen.dart';
import 'package:tippani/screens/admin_screen.dart';
import 'package:tippani/screens/admin_sources_screen.dart';
import 'package:tippani/screens/admin_update_screen.dart';
import 'package:tippani/screens/admin_users_screen.dart';
import 'package:tippani/screens/boards_screen.dart';
import 'package:tippani/screens/cover_search_screen.dart';
import 'package:tippani/screens/grimmory_gateway_screen.dart';
import 'package:tippani/screens/koreader_setup_screen.dart';
import 'package:tippani/screens/metadata_tools_screen.dart';
import 'package:tippani/screens/prefs_screens.dart';
import 'package:tippani/screens/quote_context_screen.dart';
import 'package:tippani/screens/source_files_screen.dart';
import 'package:tippani/screens/staging_screen.dart';
import 'package:tippani/screens/voice_screen.dart';
import 'package:tippani/screens/work_screen.dart';
import 'package:tippani/screens/work_source_screen.dart';
import 'package:tippani/tools/cover_search.dart';

import '../support/fake_admin.dart';
import 'review_data.dart';
import 'review_rig.dart';
import 'review_scenarios.dart';

class _Covers implements CoverSearch {
  @override
  bool get available => true;

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      Future<List<CoverOption>>.value(const []);
}

bool _inside(Element e) {
  var found = false;
  e.visitAncestorElements((a) {
    final w = a.widget;
    if (w is ButtonStyleButton ||
        w is IconButton ||
        w is ListTile ||
        w is RawChip) {
      found = true;
      return false;
    }
    return true;
  });
  return found;
}

Finder _controls() => find.byElementPredicate((e) {
  final w = e.widget;
  final pressable =
      (w is ButtonStyleButton && w.onPressed != null) ||
      (w is IconButton && w.onPressed != null) ||
      (w is ListTile && w.onTap != null) ||
      w is RawChip ||
      (w is InkWell && w.onTap != null);
  return pressable && !_inside(e);
});

String _face(Rig r) => r.t
    .widgetList<Text>(find.byType(Text))
    .map((t) => t.data ?? '')
    .join('|')
    .replaceAll(RegExp(r'\d+'), '#');

final _faces = <String>{};

/// Presses the controls of the screen in front, one after another, coming back after each.
Future<void> _press(
  Rig r,
  String name,
  Future<void> Function() open, {
  int depth = 1,
  List<int> path = const [],
}) async {
  Future<Route<dynamic>?> reach() async {
    await r.home();
    await open();
    for (final step in path) {
      final f = _controls();
      if (step >= f.evaluate().length) break;
      await r.t.ensureVisible(f.at(step));
      await r.t.tap(f.at(step), warnIfMissed: false);
      await r.settle(2);
      await r.real(200);
    }
    return topRoute(r);
  }

  var base = await reach();
  final count = _controls().evaluate().length;
  final kinds = <String, int>{};
  var spoiled = false;
  for (var i = 0; i < count && i < 40; i++) {
    try {
      if (spoiled || topRoute(r) != base) base = await reach();
      spoiled = false;
      final f = _controls();
      if (i >= f.evaluate().length) break;
      // forty rows of one list are one kind of press
      final w = f.evaluate().elementAt(i).widget;
      final kind = '${w.runtimeType}';
      if ((kinds[kind] = (kinds[kind] ?? 0) + 1) > 8) continue;
      final before = _face(r);
      await r.t.ensureVisible(f.at(i));
      await r.settle(1);
      await r.t.tap(f.at(i), warnIfMissed: false);
      await r.settle(2);
      await r.real(200);
      final opened = topRoute(r) != base;
      final now = _face(r);
      if (now == before) continue;
      spoiled = !opened;
      if (!_faces.add(now)) continue;
      r.screen = name;
      await r.shot(
        '${path.isEmpty ? '' : 'inside ${path.join('.')}, '}pressed control ${i + 1}',
        data: opened ? 'what the press opened' : 'the page after the press',
      );
      if (opened && depth > 0 && topRoute(r) is! PopupRoute) {
        await _press(r, name, open, depth: depth - 1, path: [...path, i]);
        spoiled = true;
      }
    } on Object catch (e) {
      r.note('pressing control ${i + 1} on $name: ${'$e'.split('\n').first}');
      r.t.takeException();
      spoiled = true;
    }
  }
}

Scenario _screen(
  String name,
  Widget Function(Rig r) build, {
  int depth = 1,
  bool hard = true,
}) => Scenario('press $name', (r) async {
  _faces.clear();
  r.screen = name;
  await r.push(build(r));
  await r.real(500);
  await r.shot('open', data: 'the screen as it opens', matrix: true);
  if (find.byType(Scrollable).evaluate().isNotEmpty) {
    for (var i = 1; i <= 3; i++) {
      await r.scroll(700);
      await r.shot('scrolled $i', data: 'further down');
    }
  }
  // the presses are pictured in light only
  if (r.variant.id != 'light') return;
  await _press(r, name, () async {
    await r.push(build(r));
    await r.real(200);
  }, depth: depth);
}, hard: hard);

final pressScenarios = <Scenario>[
  _screen('Account', (r) => AccountScreen(account: r.harness.account!, photos: null)),
  _screen(
    'Server administration',
    (r) => AdminScreen(
      service: r.harness.admin!,
      myName: 'reviewer',
      controller: r.controller,
    ),
    depth: 0,
  ),
  _screen(
    'Admin users',
    (r) => AdminUsersScreen(service: r.harness.admin!, myName: 'reviewer'),
  ),
  _screen('Admin jobs', (r) => AdminJobsScreen(service: r.harness.admin!)),
  _screen(
    'Admin backup',
    (r) =>
        AdminBackupScreen(service: r.harness.admin!, files: FakeServerFiles()),
  ),
  _screen('Admin update', (r) => AdminUpdateScreen(service: r.harness.admin!)),
  _screen('Admin folders', (r) => AdminFoldersScreen(service: r.harness.admin!)),
  _screen('Admin sources', (r) => AdminSourcesScreen(service: r.harness.admin!)),
  _screen('Backup and restore', (r) => BackupScreen(harness: r.harness)),
  _screen("What's new", (r) => ChangelogScreen(harness: r.harness), depth: 0),
  _screen('App log', (r) => LogScreen(log: r.harness.log), depth: 0),
  _screen(
    'KOReader setup',
    (r) => KoreaderSetupScreen(
      service: r.harness.koreader!,
      sync: r.harness.koreaderSync,
    ),
  ),
  _screen(
    'Grimmory',
    (r) => GrimmoryGatewayScreen(
      call: grimmoryGatewayCallFor(r.controller),
      capabilities: r.controller.check?.capabilities,
    ),
  ),
  _screen(
    'Source files',
    (r) => SourceFilesScreen(
      service: r.harness.sources!,
      library: r.lib,
      picker: r.harness.sourcePicker,
    ),
  ),
  _screen('Manage boards', (r) => BoardsScreen(store: r.lib)),
  _screen('Voice capture', (r) => const VoiceScreen(), depth: 0),
  _screen(
    'Find a cover',
    (r) => CoverSearchScreen(
      search: _Covers(),
      work: r.seeded.works['dracula-1897']!,
    ),
    depth: 0,
  ),
  _screen(
    'Link a source',
    (r) => WorkSourceScreen(
      work: r.seeded.works['dracula-1897']!,
      service: r.harness.workEdit!,
    ),
    depth: 0,
  ),
  _screen(
    'Review fetched details',
    (r) => ReverifyReviewScreen(
      service: r.harness.metadata!,
      note: '1 work has changes, 1 could not be checked',
      items: const [
        ReverifyItem(
          type: 'book',
          id: 1,
          title: 'The Extraordinarily Long and Winding Chronicle of a Title',
          status: 'ok',
          source: 'openlibrary',
          diffs: [],
        ),
        ReverifyItem(
          type: 'movie',
          id: 2,
          title: 'পথের পাঁচালী',
          status: 'error',
          error: 'the source answered 503 Service Unavailable',
        ),
      ],
    ),
  ),
  _screen('Import review', (r) => StagingScreen(service: r.fakes.imports)),
  _screen(
    'Book page',
    (r) => WorkScreen(
      store: r.lib,
      workId: r.seeded.works['dracula-1897']!.id,
      picker: r.harness.picker,
    ),
  ),
  _screen(
    'Passage around a quote',
    (r) => QuoteContextScreen(
      quote: r.seeded.quotes['dracula']!,
      work: r.seeded.works['dracula-1897']!,
    ),
  ),
  _screen('Colour settings', (r) => const ColoursScreen()),
  _screen('Section settings', (r) => const SectionsScreen()),
  _screen('Review settings', (r) => const ReviewPrefsScreen()),
  Scenario('press dialogs', (r) async {
    r.screen = 'Frame a picture';
    showFrame(
      r.nav,
      bytes: File('$madeCovers/wide.png').readAsBytesSync(),
      name: 'Ada Lovelace',
    );
    await r.real(800);
    await r.shot('open', data: 'framing a wide picture', matrix: true);
  }, hard: true),
];
