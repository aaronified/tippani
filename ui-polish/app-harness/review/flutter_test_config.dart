// The review gallery's own test config: the suite's config throws when a screen shows an untranslated token, which
// would stop a capture half way; here the token is noted as a finding and the capture goes on.
import 'dart:async';
import 'dart:io';

import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:tippani/l10n/english.g.dart';

final seenTokens = <String>{};

Future<void> testExecutable(FutureOr<void> Function() testMain) async {
  TestWidgetsFlutterBinding.ensureInitialized();
  SchedulerBinding.instance.addPersistentFrameCallback((_) {
    void walk(RenderObject o) {
      if (o is RenderParagraph) {
        final t = o.text.toPlainText().trim();
        if (t.contains('.') &&
            !t.contains(' ') &&
            englishTokens.containsKey(t) &&
            seenTokens.add(t)) {
          File('build/review/tokens.txt')
            ..createSync(recursive: true)
            ..writeAsStringSync('$t\n', mode: FileMode.append);
        }
      }
      o.visitChildren(walk);
    }

    for (final v in RendererBinding.instance.renderViews) {
      walk(v);
    }
  });
  await testMain();
}
