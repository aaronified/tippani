// The screens the second review listed as not captured: the colours screen, the import queue's sheets, a character's
// sheet over a quote's passage, the cast dialogs, the server's folder browser, Grimmory's turn-off sheet and the
// picture viewer with a picture in it. Scratch tooling.
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:tippani/library/models.dart';
import 'package:tippani/detail/image_viewer.dart';
import 'package:tippani/screens/quote_context_screen.dart';
import 'package:tippani/screens/source_files_screen.dart';
import 'package:tippani/screens/staging_screen.dart';
import 'package:tippani/screens/theme_colours_screen.dart';
import 'package:tippani/screens/work_screen.dart';
import 'package:tippani/sources/sources_service.dart';
import 'package:tippani/theme/tabler.dart';
import 'package:tippani/tools/quote_context.dart';
import 'package:tippani/widgets/toggles.dart';

import 'review_data.dart';
import 'review_rig.dart';
import 'review_scenarios.dart';

class _Passage implements QuoteContextSource {
  @override
  Future<QuoteContext?> fetch(Quote quote, Work? work, {int? before, int? after}) async => const QuoteContext(
    before:
        'Jonathan Harker sat in the coach and wrote in his journal. The driver would not look at him.\n\n'
        'Count Dracula stood at the door, a tall old man, clean shaven save for a long white moustache.',
    body: 'Welcome to my house! Enter freely and of your own will!',
    after:
        'Harker stepped over the threshold. Count Dracula moved impulsively forward, and Mina Harker, far away in '
        'Exeter, knew nothing of it.\n\nVan Helsing would come later.',
    unit: 'paragraph',
    shownBefore: 2,
    shownAfter: 2,
    storedBefore: 2,
    storedAfter: 2,
    boundBefore: true,
    boundAfter: true,
  );
}

Future<void> _close(Rig r) async {
  final n = Navigator.of(r.nav, rootNavigator: true);
  if (n.canPop()) n.pop();
  await r.settle();
}

final moreScenarios = <Scenario>[
  Scenario('more: theme colours', (r) async {
    r.screen = 'App colours';
    await r.push(ThemeColoursScreen(choice: r.harness.themeChoice));
    await r.shot('open', data: 'the phone\'s own colours in use', matrix: true);
    await r.scroll(600);
    await r.shot('scrolled 1', data: 'further down');
    await r.scroll(-900);
    for (final name in ['Forest', 'Ocean', 'Plum', 'Ember', 'Slate']) {
      if (await r.tap(name, quiet: true)) {
        await r.shot('after choosing $name', data: 'a palette chosen');
        break;
      }
    }
  }, hard: true),

  Scenario('more: staging sheets', (r) async {
    r.screen = 'Import review: sheets';
    await r.push(StagingScreen(service: r.fakes.imports));
    await r.real(400);
    // tick two rows, which brings the selection's bar
    final boxes = find.byType(AppCheckBox);
    if (boxes.evaluate().length < 2) return r.note('no rows to tick');
    await r.t.tap(boxes.at(1), warnIfMissed: false);
    await r.settle();
    await r.shot('rows ticked', data: 'the selection bar', matrix: true);
    for (final (label, what) in [('Edit fields', 'fields'), ('Locations', 'shift'), ('Move', 'move')]) {
      if (!await r.tap(label, contains: label == 'Move', quiet: false)) continue;
      await r.real(300);
      await r.shot('$what sheet', data: 'opened from the selection bar', matrix: true);
      await r.scroll(300);
      await r.shot('$what sheet scrolled 1', data: 'further down');
      await _close(r);
    }
    // a quote's own sheet, and its trim
    await r.t.tap(boxes.at(1), warnIfMissed: false);
    await r.settle();
    if (!await r.tap('Listen to them', contains: true)) return;
    await r.real(300);
    await r.shot('a quote opened', data: 'the staged quote sheet', matrix: true);
    if (await r.tap('Trim to sentences', quiet: false)) {
      await r.real(300);
      await r.shot('trim sheet', data: 'sentences to keep', matrix: true);
      await _close(r);
    }
  }, hard: true),

  Scenario('more: character sheet', (r) async {
    r.screen = 'Quote in context: character';
    final w = r.seeded.works['dracula-1897']!;
    await r.lib.setWorkDetails(
      w.id,
      const WorkDetails(
        cast: [
          CastMember(character: 'Count Dracula', actor: 'Bela Lugosi'),
          CastMember(character: 'Jonathan Harker'),
          CastMember(character: 'Mina Harker', actor: 'An Actress With a Very Long Name Indeed, Third of Her Line'),
          CastMember(character: 'Van Helsing'),
        ],
      ),
    );
    final work = (await r.lib.work(w.id))!;
    await r.push(
      ContextScope(
        source: _Passage(),
        child: QuoteContextScreen(quote: r.seeded.quotes['dracula']!, work: work),
      ),
    );
    await r.real(500);
    await r.shot('the passage', data: 'four characters named in it', matrix: true);
    if (await r.tap('Count Dracula', quiet: false)) {
      await r.real(300);
      await r.shot('a character pressed', data: 'the character sheet', matrix: true);
      await _close(r);
    }
    if (await r.tap('Mina Harker', quiet: true)) {
      await r.real(300);
      await r.shot('a long performer', data: 'the character sheet');
      await _close(r);
    }
  }, hard: true),

  Scenario('more: cast dialogs', (r) async {
    r.screen = 'Work page: cast';
    final w = r.seeded.works['film']!;
    await r.lib.setWorkServerId(w.id, 501);
    await r.lib.setWorkDetails(
      w.id,
      WorkDetails(
        status: 'watching',
        cast: [
          const CastMember(id: 1, character: 'Johnnie Gray', actor: 'Buster Keaton'),
          const CastMember(id: 2, character: 'Annabelle Lee', actor: 'Marion Mack'),
          CastMember(id: 3, character: hundredCharName, actor: ''),
        ],
      ),
    );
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
    await r.shot('a film with a cast', data: 'three rows', matrix: true);
    final pencil = find.byKey(const ValueKey('cast-edit'));
    if (pencil.evaluate().isEmpty) {
      await r.scroll(500);
    }
    if (pencil.evaluate().isEmpty) return r.note('no cast pencil');
    await r.t.ensureVisible(pencil.first);
    await r.settle();
    await r.t.tap(pencil.first, warnIfMissed: false);
    await r.settle();
    await r.shot('cast being edited', data: 'what the cast offers', matrix: true);
    if (await r.tap('Add to the cast', quiet: false)) {
      await r.shot('add a cast row', data: 'the dialog, empty', matrix: true);
      await r.type('Johnnie Gray, the engineer of the General and hero of this film');
      await r.shot('add a cast row, typed', data: 'a long character typed');
      await _close(r);
    }
    if (await r.tap('IMDb', contains: true, quiet: false)) {
      await r.shot('imdb dialog', data: 'the link asked for', matrix: true);
      await r.type('not a link');
      await r.shot('imdb dialog, typed', data: 'something that is no link');
      await _close(r);
    }
    if (await r.tap('Johnnie Gray', contains: true, quiet: true)) {
      await r.real(200);
      await r.shot('a cast chip pressed while editing', data: 'the row\'s own dialog or menu');
      await _close(r);
    }
  }, hard: true),

  Scenario('more: browse server folders', (r) async {
    r.screen = 'Source files: browse';
    r.fakes.sources.folders = {
      '': [
        const FolderEntry(name: 'films', rel: 'films', dir: true),
        FolderEntry(name: s200, rel: 'long', dir: true),
        const FolderEntry(name: 'বাংলা', rel: 'bn', dir: true),
        const FolderEntry(name: 'readme.txt', rel: 'readme.txt', dir: false, size: 12),
        const FolderEntry(name: 'The.General.1926.1080p.BluRay.x264.en.srt', rel: 'g.srt', dir: false, size: 84123),
        FolderEntry(name: '$s200.epub', rel: 'l.epub', dir: false, size: 1234567890),
        for (var i = 1; i <= 12; i++) FolderEntry(name: 'Book $i.epub', rel: 'b$i.epub', dir: false, size: i * 40000),
      ],
      'films': [
        const FolderEntry(name: 'The General (1926)', rel: 'films/The General (1926)', dir: true),
      ],
      'bn': const [],
    };
    await r.push(SourceFilesScreen(service: r.harness.sources!, library: r.lib, picker: r.harness.sourcePicker));
    await r.real(300);
    await r.tap('Add', quiet: true);
    await r.shot('the add tab', data: 'two ways to attach', matrix: true);
    if (!await r.tap('From a folder on the server')) return;
    await r.real(300);
    await r.shot('the top folder', data: 'folders and files, long names', matrix: true);
    await r.scroll(600);
    await r.shot('the top folder scrolled 1', data: 'further down');
    await r.scroll(-900);
    if (await r.tap('films', quiet: true)) {
      await r.shot('inside a folder', data: 'one folder in it');
      await r.back();
    }
    if (await r.tap('বাংলা', quiet: true)) {
      await r.shot('an empty folder', data: 'nothing in it');
    }
  }, hard: true),

  Scenario('more: picture viewer', (r) async {
    r.screen = 'Picture viewer';
    for (final (file, title) in [('dracula.jpg', 'Dracula'), ('safety-last.jpg', s200), ('../../../build/review/covers/tall.png', 'A tall picture')]) {
      showImageViewer(r.nav, image: Image.file(File('$fixtureCovers/$file')), title: title);
      await r.settle();
      await r.real(600);
      await r.shot('$file', data: 'a picture full screen', matrix: file == 'dracula.jpg');
      await _close(r);
    }
  }, hard: true),
];
