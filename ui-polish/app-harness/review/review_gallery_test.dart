// THE REVIEW GALLERY: every screen of the app, over the hostile library in review_data.dart, as phone-sized PNGs for
// an outside reviewer who sees only pictures. Temporary tooling; not part of a normal run:
//
//   python3 test/review/make_fonts.py          # once: the app's fonts with the scripts they lack merged in
//   TIPPANI_REVIEW=1 flutter test test/review/review_gallery_test.dart
//
// TIPPANI_REVIEW_ONLY=<regex> runs only the scenarios whose name matches; TIPPANI_REVIEW_OUT moves the pictures.
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart' show debugDisableShadows;
import 'package:flutter_test/flutter_test.dart';

import 'review_data.dart';
import 'review_more.dart';
import 'review_new.dart';
import 'review_presses.dart';
import 'review_rig.dart';
import 'review_scenarios.dart';

final run = Platform.environment.containsKey('TIPPANI_REVIEW');
final only = Platform.environment['TIPPANI_REVIEW_ONLY'];

void main() {
  setUpAll(() async {
    if (!run) return;
    await loadFonts();
    await makeCovers();
    final f = File('build/review/manifest.tsv');
    if (f.existsSync() && only == null) f.deleteSync();
    final d = Directory(outDir);
    if (d.existsSync() && only == null) d.deleteSync(recursive: true);
  });

  tearDownAll(() {
    if (!run) return;
    File('build/review/findings.txt')
      ..createSync(recursive: true)
      ..writeAsStringSync('${findings.join('\n')}\n');
  });

  for (final s in [...scenarios, ...pressScenarios, ...newScenarios, ...moreScenarios]) {
    if (only != null && !RegExp(only!).hasMatch(s.name)) continue;
    for (final v in [...baseVariants, if (s.hard) ...hardVariants]) {
      testWidgets('${s.name} [${v.id}]', (t) async {
        final r = Rig(t, v, s.world);
        final previous = FlutterError.onError;
        FlutterError.onError = (d) {
          final what = d.exceptionAsString().split('\n').first;
          // where in the app it happened: the first frame of the app's own code, or the widget being built
          final frame = (d.stack?.toString().split('\n') ?? const <String>[])
              .firstWhere(
                (l) => l.contains('package:tippani/'),
                orElse: () => '',
              );
          final widgetAt = RegExp(r'/lib/[^\s:]+\.dart:\d+')
              .firstMatch(d.toString())
              ?.group(0);
          final at = widgetAt != null
              ? ' at $widgetAt'
              : frame.isNotEmpty
              ? ' at ${RegExp(r'package:tippani/\S+').firstMatch(frame)?.group(0) ?? frame.trim()}'
              : (d.context != null
                    ? ' (${d.context.toString().split('\n').first})'
                    : '');
          findings.add('[${r.screen} / ${v.id}] EXCEPTION: $what$at');
        };
        try {
          await r.boot();
          await s.body(r);
        } on Object catch (e, st) {
          findings.add(
            '[${r.screen} / ${v.id}] SCENARIO STOPPED: ${e.toString().split('\n').first} ${st.toString().split('\n').where((l) => l.contains('tippani')).take(2).join(' | ')}',
          );
        } finally {
          FlutterError.onError = previous;
          debugDisableShadows = true;
        }
        await t.pumpWidget(const SizedBox());
        await t.pump(const Duration(seconds: 1));
      }, skip: !run);
    }
  }
}
