// The screens the first gallery only reached in their error or empty state, over fakes that answer. Scratch tooling.
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart' show debugDisableShadows;
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:tippani/api/abs_gateway.dart';
import 'package:tippani/api/api_client.dart';
import 'package:tippani/api/capabilities.dart';
import 'package:tippani/api/grimmory_gateway.dart';
import 'package:tippani/api/speech_models.dart';
import 'package:tippani/metadata/metadata_service.dart';
import 'package:tippani/screens/abs_gateway_screen.dart';
import 'package:tippani/screens/cover_search_screen.dart';
import 'package:tippani/screens/grimmory_gateway_screen.dart';
import 'package:tippani/screens/metadata_tools_screen.dart';
import 'package:tippani/screens/speech_models_admin_screen.dart';
import 'package:tippani/screens/work_source_screen.dart';
import 'package:tippani/tools/cover_search.dart';
import 'package:tippani/tools/work_edit_service.dart';
import 'package:tippani/library/models.dart';

import 'review_data.dart';
import 'review_rig.dart';

late String imageBase;

class _Covers implements CoverSearch {
  @override
  bool get available => true;

  @override
  Future<List<CoverOption>> find({
    required WorkKind kind,
    String title = '',
    String creator = '',
    String isbn = '',
    int? year,
  }) async => [
    for (final (i, s) in const [
      'Google Books',
      'Open Library',
      'Amazon',
      'Wikidata',
      'Web images',
      'Web images',
      'A supplier with a very long name indeed',
      'Open Library',
      'Google Books',
    ].indexed)
      CoverOption(
        url: '$imageBase/$i/${['dracula.jpg', 'ulysses.jpg', 'the-general.jpg'][i % 3]}',
        source: s,
      ),
  ];

  @override
  Future<Uint8List> download(String url) async => Uint8List(0);
}

class _Sources implements WorkEditService {
  @override
  Future<List<SourceCandidate>> findSources(Work work) async => [
    SourceCandidate(source: 'google', sourceId: 'a', title: 'Dracula', creator: 'Bram Stoker', year: 1897, cover: '$imageBase/a/dracula.jpg'),
    SourceCandidate(source: 'openlibrary', sourceId: 'b', title: 'Dracula: A Mystery Story, with the Original Preface, Deleted Chapters and Notes by the Editor', creator: sixAuthors, year: 2011, cover: '$imageBase/b/ulysses.jpg'),
    const SourceCandidate(source: 'amazon', sourceId: 'c', title: 'ড্রাকুলা', creator: 'ব্রাম স্টোকার', year: 1990),
    const SourceCandidate(source: 'wikidata', sourceId: 'd', title: 'Dracula', creator: ''),
  ];

  @override
  dynamic noSuchMethod(Invocation invocation) => Future<void>.value();
}

const _items = [
  ReverifyItem(
    type: 'book',
    id: 1,
    title: 'The Extraordinarily Long and Winding Chronicle of a Title',
    status: 'ok',
    source: 'openlibrary',
    diffs: [
      FieldDiff(field: 'title', stored: 'The Extraordinarily Long Chronicle', fresh: 'The Extraordinarily Long and Winding Chronicle of a Title That Goes On', source: 'openlibrary'),
      FieldDiff(field: 'author', stored: '', fresh: 'Bram Stoker', source: 'google', alts: [FieldAlt('google', 'Bram Stoker'), FieldAlt('openlibrary', 'Abraham Stoker')]),
      FieldDiff(field: 'year', stored: 1897, fresh: 1898, source: 'wikidata'),
      FieldDiff(field: 'description', stored: '', fresh: 'A long synopsis that goes on for several lines, because a publisher wrote it and a publisher is paid by the adjective. Jonathan Harker travels to Transylvania.', source: 'google'),
      FieldDiff(field: 'genres', stored: ['Horror'], fresh: ['Horror', 'Gothic fiction', 'Epistolary novel', 'Vampires'], source: 'openlibrary'),
      FieldDiff(field: 'identity', stored: '', fresh: 'openlibrary:OL85892W', source: 'openlibrary'),
    ],
  ),
  ReverifyItem(type: 'movie', id: 2, title: 'পথের পাঁচালী', status: 'error', error: 'the source answered 503 Service Unavailable'),
];

http.Response _json(Object o) => http.Response.bytes(utf8.encode(jsonEncode(o)), 200, headers: {'content-type': 'application/json'});

Map<String, Object?> _conn({required bool connected, bool grimmory = false}) => {
  'connected': connected,
  'address': connected ? 'https://books.a-very-long-subdomain-name.home.example.org:8443/audiobookshelf' : '',
  'username': connected ? 'alexandria.the.librarian@example.org' : '',
  'libraries': connected ? ['l1'] : <String>[],
  'last_run_at': connected ? '2026-12-20T08:15:00Z' : '',
  'last_outcome': connected ? 'ok' : '',
  'last_message': connected ? '1,204 books linked, 37 missing' : '',
  'linked': 1204,
  'missing': 37,
  if (grimmory) ...{
    'rating_scale': 5,
    'push': true,
    'db_state': connected ? 'ready' : 'not_set_up',
    'db_host': connected ? 'books.example.org' : '',
    'db_port': 3306,
    'db_name': 'grimmory',
    'db_user': connected ? 'tippani_readonly' : '',
  },
};

ApiClient _client({required bool connected}) => ApiClient(
  base: Uri.parse('https://tippani.example.org/api'),
  client: MockClient((r) async {
    final p = r.url.path;
    if (p.endsWith('/libraries')) {
      return _json({
        'libraries': [
          {'id': 'l1', 'name': 'Audiobooks', 'chosen': true},
          {'id': 'l2', 'name': 'A library with an unreasonably long name that the owner typed', 'chosen': false},
          {'id': 'l3', 'name': 'বাংলা বই', 'chosen': false},
        ],
      });
    }
    if (p.endsWith('/models/speech')) {
      Map<String, Object?> m(String id, String state, [String msg = '']) => {
        'id': id,
        'language': 'en',
        'size_bytes': id == whisperTinyId ? 41000000 : 157000000,
        'state': state,
        'message': msg,
        'licence': 'MIT',
        'source': 'https://huggingface.co/csukuangfj/sherpa-onnx-whisper-tiny.en',
        'files': [
          {'name': 'encoder.int8.onnx', 'size': 12900000, 'sha256': 'ab' * 32},
          {'name': 'decoder.int8.onnx', 'size': 28100000, 'sha256': 'cd' * 32},
        ],
      };
      return _json({
        'models': [
          m(whisperTinyId, connected ? 'ready' : 'absent'),
          m(whisperBaseId, connected ? 'failed' : 'fetching', connected ? 'could not fetch encoder.int8.onnx: connection reset by peer after 41 MB' : ''),
        ],
      });
    }
    if (p.endsWith('/integrations/grimmory')) return _json(_conn(connected: connected, grimmory: true));
    if (p.endsWith('/integrations/abs')) return _json(_conn(connected: connected));
    return _json(<String, Object?>{});
  }),
);

const _caps = Capabilities(
  version: '3.23.0',
  apiRevision: 15,
  minClientRevision: 1,
  features: {'abs-gateway', 'grimmory-sync', 'grimmory-files', 'grimmory-database', 'speech-models'},
);

Future<void> _screen(Rig r, String name, Widget screen, {int scrolls = 2, String data = 'fakes that answer'}) async {
  r.screen = name;
  await r.push(screen);
  await r.real(600);
  await r.shot('open', data: data, matrix: true);
  for (var i = 1; i <= scrolls; i++) {
    await r.scroll(600);
    await r.shot('scrolled $i', data: data, matrix: false);
  }
  await r.home();
}

void main() {
  final run = Platform.environment.containsKey('TIPPANI_REVIEW');
  HttpServer? server;

  setUpAll(() async {
    if (!run) return;
    await loadFonts();
    await makeCovers();
  });
  tearDownAll(() async {
    await server?.close(force: true);
    if (!run) return;
    File('build/review/findings.txt')
      ..createSync(recursive: true)
      ..writeAsStringSync('${findings.join('\n')}\n');
  });

  for (final v in [...baseVariants, ...hardVariants]) {
    testWidgets('missing screens [${v.id}]', (t) async {
      HttpOverrides.global = null;
      await t.runAsync(() async {
        server ??= await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
        if (imageBase0 == null) {
          server!.listen((q) async {
            final f = File('$fixtureCovers/${q.uri.pathSegments.last}');
            if (f.existsSync()) {
              q.response.add(f.readAsBytesSync());
            } else {
              q.response.statusCode = 404;
            }
            await q.response.close();
          });
        }
        imageBase0 = 'http://127.0.0.1:${server!.port}';
        imageBase = imageBase0!;
      });
      final r = Rig(t, v, const World());
      final previous = FlutterError.onError;
      FlutterError.onError = (d) {
        findings.add('[${r.screen} / ${v.id}] EXCEPTION: ${d.exceptionAsString().split('\n').first}');
      };
      try {
        await r.boot();
        final work = r.seeded.works['dracula-1897']!;
        if (Platform.environment.containsKey('TIPPANI_REVIEW_TURNOFF')) {
          // Grimmory's "Turn off" sheet alone: one press from the connected screen
          final c = _client(connected: true);
          r.screen = 'Grimmory: turn off';
          await r.push(GrimmoryGatewayScreen(call: <T>(run) => run(GrimmoryGatewayApi(c)), capabilities: _caps));
          await r.real(600);
          if (await r.tap('Turn off')) {
            await r.real(300);
            await r.shot('the sheet', data: 'two ways to turn faster reading off', matrix: true);
            if (await r.tap('Turn off and remove the login', quiet: true)) {
              await r.shot('removing the login', data: 'the administrator login asked for', matrix: true);
            }
          }
          return;
        }
        await _screen(r, 'Find a cover', CoverSearchScreen(search: _Covers(), work: work), scrolls: 1);
        await _screen(r, 'Which one is it', WorkSourceScreen(work: work, service: _Sources()), scrolls: 1);
        await _screen(r, 'What the web says', ReverifyReviewScreen(service: r.harness.metadata!, note: '1 work has changes, 1 could not be checked', items: _items), scrolls: 2);
        for (final connected in [true, false]) {
          final c = _client(connected: connected);
          final tag = connected ? 'connected' : 'not connected';
          await _screen(r, 'Audiobookshelf settings ($tag)', AbsGatewayScreen(call: <T>(run) => run(AbsGatewayApi(c)), capabilities: _caps), data: tag);
          await _screen(r, 'Grimmory settings ($tag)', GrimmoryGatewayScreen(call: <T>(run) => run(GrimmoryGatewayApi(c)), capabilities: _caps), scrolls: 3, data: tag);
          await _screen(r, 'Speech models ($tag)', SpeechModelsAdminScreen(call: <T>(run) => run(SpeechModelsApi(c)), capabilities: _caps, admin: true, pollEvery: const Duration(minutes: 30)), scrolls: 1, data: connected ? 'one ready, one failed' : 'one absent, one fetching');
        }
      } on Object catch (e, st) {
        findings.add('[${r.screen} / ${v.id}] SCENARIO STOPPED: ${e.toString().split('\n').first} ${st.toString().split('\n').where((l) => l.contains('review_missing')).take(2).join(' | ')}');
      } finally {
        FlutterError.onError = previous;
        debugDisableShadows = true;
      }
      await t.pumpWidget(const SizedBox());
      await t.pump(const Duration(seconds: 1));
    }, skip: !run);
  }
}

String? imageBase0;
