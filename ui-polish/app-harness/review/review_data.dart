// THE HOSTILE LIBRARY the review gallery is captured over: every edge case we could think of, in one place, so an
// outside reviewer looking only at pictures sees how the app copes with names too long, too short, in other scripts,
// counts too large, pictures broken or oddly shaped. Temporary tooling for a one-off review (see review_gallery_test).
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/foundation.dart';
import 'package:tippani/library/cover_cache.dart';
import 'package:tippani/library/kind_fields.dart';
import 'package:tippani/library/library_store.dart';
import 'package:tippani/library/models.dart';
import 'package:tippani/listen/portion/quote_audio.dart';

import '../support/png.dart';

const fixtureCovers = 'test/fixtures/covers';
const madeCovers = 'build/review/covers';

// ---------------------------------------------------------------- strings

final s200 =
    'The Extraordinarily Long and Winding Chronicle of a Title That Never Ends, Being a Complete and Unabridged '
    'Account, With Appendices, Footnotes, Errata, and a Preface by the Translator of the Translator (Vol. 1 of 12)';
const oneWord =
    'Pneumonoultramicroscopicsilicovolcanoconiosisandhippopotomonstrosesquippedaliophobiaandsupercalifragilisticexpialidocious';
const caps =
    'THE WAR OF THE WORLDS — UNABRIDGED, ANNOTATED, ILLUSTRATED EDITION';
const emojiTitle = '😈😂 Burn After Reading 😂😈';
const bengaliTitle = 'পথের পাঁচালী';
const bengaliAuthor = 'বিভূতিভূষণ বন্দ্যোপাধ্যায়';
const hindiTitle = 'गोदान';
const hindiAuthor = 'मुंशी प्रेमचंद';
const arabicTitle = 'ألف ليلة وليلة';
const arabicAuthor = 'مؤلف مجهول من العصر الذهبي';
const hebrewTitle = 'סיפורי חסידים';
const hebrewAuthor = 'שמואל יוסף עגנון';
const japaneseTitle = '源氏物語';
const japaneseAuthor = '紫式部';
const chineseTitle = '红楼梦';
const chineseAuthor = '曹雪芹';
const bidiTitle = 'Hello שלום مرحبا 你好 (2nd ed.) — עמוד 3';
const zalgo = 'Z̴̡̛͓a̷͚͐l̶̜̓g̸͙̈o̵̺͝ Café Ångström e\u0301le\u0300ve';
const spaced = '     Spaces Around The Title     ';
const htmlTitle = '<b>bold</b> & <script>alert("x")</script> &amp; "quotes"';
const htmlAuthor = 'Tom & Jerry <Esq.>';
const markdownTitle = '# Heading **bold** _italic_ [link](http://x.y)';
const urlTitle =
    'https://example.com/a/very/long/path/that/keeps/going?with=query&and=more&utm_source=nowhere#fragment';
final longAuthor =
    'Sir Bartholomew Maximilian Alexander-Fitzgerald de la Montgomery-Wolfeschlegelsteinhausen III';
const sixAuthors =
    'Ada Lovelace, Charles Babbage, Grace Hopper, Alan Turing, Katherine Johnson, Edsger Dijkstra';

final tenThousand = List.filled(
  180,
  'It was a bright cold day in April, and the clocks were striking thirteen. ',
).join().substring(0, 10000);
final fiftyLines = [for (var i = 1; i <= 50; i++) 'Line $i of fifty.']
    .join('\n');
const verse = '''Shall I compare thee to a summer's day?
    Thou art more lovely and more temperate:
Rough winds do shake the darling buds of May,
    And summer's lease hath all too short a date;
        Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;''';
const onlyEmoji = '😀😃😄😁😆😅😂☺️😊😇😉😌😍😘😗😎😏😐😑😒';
const arabicQuote =
    'إنما الأمم الأخلاق ما بقيت، فإن هم ذهبت أخلاقهم ذهبوا. وهذا سطر ثانٍ أطول قليلاً ليرى المراجع كيف يلتف النص.';
const hebrewQuote =
    'אם אין אני לי, מי לי? וכשאני לעצמי, מה אני? ואם לא עכשיו, אימתי?';
const bengaliQuote =
    'যেখানে দেখিবে ছাই, উড়াইয়া দেখ তাই, পাইলেও পাইতে পার অমূল্য রতন। এটি একটি দীর্ঘ বাংলা উদ্ধৃতি যাতে লাইন ভাঙা দেখা যায়।';
const mixedQuote =
    'He said "שלום" and she replied "مرحبا", then wrote 你好 and ঠিক আছে — all in one sentence (p. ১২).';
final longNote = List.filled(
  100,
  'This note goes on and on, as notes kept for years tend to. ',
).join().substring(0, 5000);
final longChapter =
    'Chapter the Forty-Second, In Which Our Hero Discovers That the Chapter Title Is Longer Than the Chapter, '
    'and Resolves to Do Something About It Before the Reader Notices';
final hundredCharName =
    'Maria-Ximena Esperanza Guadalupe de los Ángeles Fernández-Villaseñor y Castellanos-Oyarzábal Ortiz';

// tags: 40 of them on one quote, long ones, and three that differ only in case
final fortyTags = [for (var i = 1; i <= 40; i++) 'tag-number-$i'];
const longTags = [
  'an-extremely-long-tag-name-that-nobody-should-ever-type-but-someone-did',
  'philosophy/ethics/virtue/stoicism/late-roman',
  'তত্ত্ব',
  'مقولة',
  '😎cool',
];
const caseTags = ['Love', 'love', 'LOVE'];

// ---------------------------------------------------------------- covers

/// What each cover name is, for the manifest: name to a plain description.
final coverKinds = <String, String>{};

/// Writes the made-up covers once: tiny, huge, very wide, very tall, transparent, broken.
Future<void> makeCovers() async {
  Directory(madeCovers).createSync(recursive: true);
  void put(String name, List<int> bytes) {
    final f = File('$madeCovers/$name');
    if (!f.existsSync()) f.writeAsBytesSync(bytes);
  }

  put('tiny.png', noisePng(4, 6, seed: 3));
  put('huge.png', noisePng(1400, 2100, seed: 5));
  put('wide.png', noisePng(1200, 200, seed: 7));
  put('tall.png', noisePng(150, 1500, seed: 9));
  put('transparent.png', _transparentPng(300, 450));
  put('broken.png', Uint8List.fromList(List.generate(512, (i) => i % 251)));
  put('empty.png', Uint8List(0));
}

/// A PNG that is all transparent but a faint diagonal band.
Uint8List _transparentPng(int w, int h) {
  final raw = BytesBuilder();
  for (var y = 0; y < h; y++) {
    raw.addByte(0);
    for (var x = 0; x < w; x++) {
      final band = (x + y) % 60 < 6;
      raw.add(band ? [200, 40, 40, 120] : [0, 0, 0, 0]);
    }
  }
  final idat = ZLibCodec().encode(raw.takeBytes());
  final out = BytesBuilder()
    ..add(const [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  void chunk(String type, List<int> data) {
    final body = [...type.codeUnits, ...data];
    out
      ..add(_u32(data.length))
      ..add(body)
      ..add(_u32(_crc(body)));
  }

  chunk('IHDR', [..._u32(w), ..._u32(h), 8, 6, 0, 0, 0]);
  chunk('IDAT', idat);
  chunk('IEND', const []);
  return out.takeBytes();
}

List<int> _u32(int v) => [v >> 24 & 255, v >> 16 & 255, v >> 8 & 255, v & 255];
final _table = List<int>.generate(256, (n) {
  var c = n;
  for (var k = 0; k < 8; k++) {
    c = c & 1 != 0 ? 0xedb88320 ^ (c >> 1) : c >> 1;
  }
  return c;
});
int _crc(List<int> data) {
  var c = 0xffffffff;
  for (final b in data) {
    c = _table[(c ^ b) & 255] ^ (c >> 8);
  }
  return c ^ 0xffffffff;
}

/// Every cover the hostile library names: the real public-domain ones from the fixtures, and the made-up ones. A
/// name it does not know (a cover the server lost) answers nothing.
class ReviewCovers extends CoverSource {
  @override
  Future<File?> fileFor(String name) {
    for (final dir in [fixtureCovers, madeCovers]) {
      final f = File('$dir/$name');
      if (f.existsSync()) return SynchronousFuture(f);
    }
    return SynchronousFuture(null);
  }

  @override
  Future<String?> upload(Work work, Uint8List bytes, String fileName) async =>
      null;
}

// ---------------------------------------------------------------- the library

/// Handles to the rows the gallery opens by name.
class Seeded {
  final works = <String, Work>{};
  final quotes = <String, Quote>{};
  final boards = <String, Board>{};
}

/// How big a library to seed. [full] is everything; [one] is a single work and quote; [empty] is nothing.
enum Size_ { empty, one, full }

Future<Seeded> seedHostile(LibraryStore lib, {Size_ size = Size_.full}) async {
  final s = Seeded();
  if (size == Size_.empty) return s;
  if (size == Size_.one) {
    final w = await lib.addWork(
      const WorkDraft(
        title: 'Walden',
        creator: 'Henry David Thoreau',
        year: 1854,
      ),
    );
    await lib.setWorkCover(w.id, 'walden.jpg');
    s.works['walden'] = w;
    s.quotes['one'] = await lib.addQuote(
      QuoteDraft(text: 'Simplify, simplify.', workId: w.id),
    );
    return s;
  }
  await lib.bulk(() async {
    Future<Work> work(
      String key,
      String title, {
      String creator = '',
      int? year,
      bool circa = false,
      WorkKind kind = WorkKind.book,
      String language = '',
      String cover = '',
      WorkDetails? details,
    }) async {
      final w = await lib.addWork(
        WorkDraft(
          title: title,
          creator: creator,
          year: year,
          yearCirca: circa,
          kind: kind,
          language: language,
        ),
      );
      if (cover.isNotEmpty) await lib.setWorkCover(w.id, cover);
      if (details != null) await lib.setWorkDetails(w.id, details);
      return s.works[key] = (await lib.work(w.id))!;
    }

    // ---- works: titles and names
    await work('one-char', 'A');
    await work(
      'long-title',
      s200,
      creator: sixAuthors,
      year: 2001,
      cover: 'ulysses.jpg',
      details: WorkDetails(
        status: 'reading',
        progress: 37,
        description: longNote,
        genres: [
          'Literary fiction',
          'Historical',
          'Philosophy',
          'Very long genre name that wraps around',
          'অনুবাদ',
          'Romance',
          'Satire',
          'Epistolary',
        ],
        publisher:
            'Publisher of Extraordinarily Long Names & Sons, Ltd. (Est. 1823)',
        pages: 12345,
        isbn: '978-0-00-000000-2',
        subtitle:
            'A subtitle that is itself long enough to be a title elsewhere',
        rating: 7,
        favorite: true,
        cast: [
          for (var i = 1; i <= 12; i++)
            CastMember(
              character: i == 1 ? hundredCharName : 'Character number $i',
              actor: i.isEven ? 'Actor $i' : '',
            ),
        ],
      ),
    );
    await work('one-word', oneWord, creator: longAuthor, cover: 'tall.png');
    await work(
      'caps',
      caps,
      creator: 'H. G. WELLS',
      year: 1898,
      cover: 'the-war-of-the-worlds.jpg',
    );
    await work(
      'emoji',
      emojiTitle,
      creator: '😊 Anonymous 😉',
      cover: 'transparent.png',
    );
    await work(
      'bengali',
      bengaliTitle,
      creator: bengaliAuthor,
      year: 1929,
      language: 'bn',
      cover: 'wide.png',
    );
    await work(
      'hindi',
      hindiTitle,
      creator: hindiAuthor,
      year: 1936,
      language: 'hi',
    );
    await work(
      'arabic',
      arabicTitle,
      creator: arabicAuthor,
      language: 'ar',
      cover: 'broken.png',
    );
    await work(
      'hebrew',
      hebrewTitle,
      creator: hebrewAuthor,
      language: 'he',
      year: 1946,
    );
    await work(
      'japanese',
      japaneseTitle,
      creator: japaneseAuthor,
      year: 1008,
      circa: true,
      language: 'ja',
    );
    await work(
      'chinese',
      chineseTitle,
      creator: chineseAuthor,
      year: 1791,
      language: 'zh',
      cover: 'tiny.png',
    );
    await work('bidi', bidiTitle, creator: 'שם מחבר · اسم المؤلف · Author');
    await work('zalgo', zalgo, creator: 'Ëmïlé Çàfé', cover: 'empty.png');
    await work('spaced', spaced, creator: '   padded author   ');
    await work(
      'html',
      htmlTitle,
      creator: htmlAuthor,
      cover: 'missing-on-server.jpg',
    );
    await work('markdown', markdownTitle, creator: '*not* a **name**');
    await work('url', urlTitle, creator: 'https://author.example/profile');
    await work(
      'huge-cover',
      'A Book With an Enormous Cover File',
      cover: 'huge.png',
      creator: 'Big Picture',
    );

    // ---- years
    await work('year-0', 'The Year Zero Book', year: 0, creator: 'Nobody');
    await work(
      'bce',
      'The Republic',
      year: -375,
      creator: 'Plato',
      language: 'el',
    );
    await work(
      'circa',
      'Hamlet',
      year: 1600,
      circa: true,
      creator: 'William Shakespeare',
    );
    await work(
      'future',
      'Letters From the Year 3025',
      year: 3025,
      creator: 'Future Person',
    );
    await work('y999', 'Beowulf', year: 999, circa: true);
    await work('y1000', 'The Thousand-Year Book', year: 1000);

    // ---- duplicates: same title, two editions; same title, another language
    await work(
      'dracula-1897',
      'Dracula',
      creator: 'Bram Stoker',
      year: 1897,
      cover: 'dracula.jpg',
      details: const WorkDetails(status: 'completed', rating: 10),
    );
    await work(
      'dracula-1997',
      'Dracula',
      creator: 'Bram Stoker',
      year: 1997,
      details: const WorkDetails(status: 'abandoned'),
    );
    await work(
      'dracula-fr',
      'Dracula',
      creator: 'Bram Stoker',
      year: 1920,
      language: 'fr',
    );

    // ---- series with # 0, 1, 1.5, 10, 100 and gaps
    for (final n in ['0', '1', '1.5', '10', '100']) {
      await work(
        'wheel-$n',
        'The Wheel, Book $n',
        creator: 'Robert Jordan',
        year: 1990,
        details: WorkDetails(
          series: 'The Wheel #$n',
          status: n == '1' ? 'completed' : '',
        ),
      );
    }
    // a series of 40
    for (var i = 1; i <= 40; i++) {
      await work(
        'pulp-$i',
        'Pulp Adventures $i: The ${['Return', 'Revenge', 'Rise', 'Fall'][i % 4]}',
        creator: 'Lester Dent',
        year: 1933 + i,
        cover: i % 5 == 0 ? 'the-lost-world.jpg' : '',
        details: WorkDetails(series: 'Pulp Adventures #$i'),
      );
    }

    // ---- every reading status (and one the app does not know)
    const statuses = [
      '',
      'reading',
      'watching',
      'playing',
      'paused',
      'abandoned',
      'completed',
      'want-to-read-later',
    ];
    for (final st in statuses) {
      await work(
        'status-${st.isEmpty ? 'none' : st}',
        'Status: ${st.isEmpty ? '(none)' : st}',
        creator: 'Shelf Tester',
        year: 2020,
        cover: 'the-time-machine.jpg',
        details: WorkDetails(
          status: st,
          progress: st == 'reading' ? 99 : 0,
          reads: st == 'completed'
              ? const [
                  ReadEntry(
                    startedAt: '2019',
                    finishedAt: '2019-03',
                    outcome: 'finished',
                  ),
                  ReadEntry(
                    startedAt: '2021-01-01',
                    finishedAt: '2021-02-02',
                    outcome: 'finished',
                  ),
                  ReadEntry(startedAt: '2024-05', outcome: 'abandoned'),
                ]
              : const [],
        ),
      );
    }

    // ---- films, shows, games, other
    await work(
      'film',
      'The General',
      kind: WorkKind.film,
      year: 1926,
      cover: 'the-general.jpg',
      creator: 'Buster Keaton',
      details: const WorkDetails(status: 'watching'),
    );
    await work(
      'film-wide',
      'A Film With a Very Wide Poster',
      kind: WorkKind.film,
      cover: 'wide.png',
    );
    await work(
      'film-tall',
      'A Film With a Very Tall Poster',
      kind: WorkKind.film,
      cover: 'tall.png',
    );
    await work('film-nocover', 'Nosferatu', kind: WorkKind.film, year: 1922);
    await work(
      'film-real',
      'Safety Last!',
      kind: WorkKind.film,
      year: 1923,
      cover: 'safety-last.jpg',
    );
    await work(
      'film-kid',
      'The Kid',
      kind: WorkKind.film,
      year: 1921,
      cover: 'the-kid.jpg',
    );
    await work(
      'game',
      'Final Fantasy VII Remake Intergrade — Episode INTERmission',
      kind: WorkKind.game,
      year: 2021,
    );
    await work(
      'other',
      'A thing that is none of the above',
      kind: WorkKind.other,
    );
    // a show with 200 episodes, one with no title
    for (var i = 1; i <= 200; i++) {
      await work(
        'ep-$i',
        i == 7
            ? 'Episode 7'
            : 'Episode $i: ${i == 3 ? s200 : 'The ${i}th Hour'}',
        kind: WorkKind.show,
        year: 1990 + i ~/ 20,
        details: WorkDetails(series: 'The Endless Show #$i'),
      );
    }
    // a book read as episodes (books of one show stack)
    for (var i = 1; i <= 3; i++) {
      await work(
        'part-$i',
        'Part $i',
        creator: 'Charles Dickens',
        details: WorkDetails(series: 'The Pickwick Papers (serialised) #$i'),
      );
    }
    // the real covers, plain, so the shelf has the normal case too
    for (final (t, c, y, cov) in [
      ('Walden', 'Henry David Thoreau', 1854, 'walden.jpg'),
      (
        "Alice's Adventures in Wonderland",
        'Lewis Carroll',
        1865,
        'alice-in-wonderland.jpg',
      ),
      ('The Great Gatsby', 'F. Scott Fitzgerald', 1925, 'the-great-gatsby.jpg'),
      (
        'A Tale of Two Cities',
        'Charles Dickens',
        1859,
        'a-tale-of-two-cities.jpg',
      ),
      ('Don Quixote', 'Miguel de Cervantes', 1605, 'don-quixote.jpg'),
      (
        'The Adventures of Sherlock Holmes',
        'Arthur Conan Doyle',
        1892,
        'sherlock-holmes.jpg',
      ),
    ]) {
      await work('real-$t', t, creator: c, year: y, cover: cov);
    }

    // ---- quote counts: 0 (most works), 1, 999, 10,000
    final one = await work(
      'count-1',
      'A Book With Exactly One Quote',
      creator: 'Single',
    );
    await lib.addQuote(QuoteDraft(text: 'The only one.', workId: one.id));
    final w999 = await work(
      'count-999',
      'A Book With 999 Quotes',
      creator: 'Prolific',
      cover: 'don-quixote.jpg',
    );
    for (var i = 1; i <= 999; i++) {
      await lib.addQuote(
        QuoteDraft(
          text: 'Quote $i of nine hundred and ninety-nine.',
          workId: w999.id,
          location: '$i',
          color: quoteColorsCycle[i % 6],
        ),
      );
    }
    final w10k = await work(
      'count-10k',
      'A Book With 10,000 Quotes',
      creator: 'Most Prolific',
      cover: 'sherlock-holmes.jpg',
      year: 1892,
    );
    for (var i = 1; i <= 10000; i++) {
      await lib.addQuote(
        QuoteDraft(
          text: 'Ten-thousand quote number $i.',
          workId: w10k.id,
          speaker: i % 3 == 0 ? 'Sherlock Holmes' : '',
          location: '${i ~/ 10}',
        ),
      );
    }

    // ---- boards
    for (final (k, n, c) in [
      ('plain', 'Favourites', ''),
      (
        'long',
        'A board whose name is far too long to fit on any reasonable phone screen at all',
        'blue',
      ),
      ('empty', 'Empty board', 'pink'),
      ('emoji', '😍😍😍', 'orange'),
      ('bn', 'প্রিয় উক্তি', 'green'),
    ]) {
      s.boards[k] = await lib.addBoard(n, color: c);
    }

    // ---- the hard quotes, all on the long-title work or the ones they belong to
    final main = s.works['long-title']!;
    final now = DateTime.now();
    Future<Quote> q(
      String key,
      String text, {
      Work? on,
      bool standalone = false,
      String speaker = '',
      String chapter = '',
      String location = '',
      String note = '',
      String translation = '',
      String language = '',
      String color = 'yellow',
      bool favorite = false,
      DateTime? at,
      List<String> tags = const [],
      String board = '',
      QuoteAudio? audio,
      KindFields? kind,
    }) async {
      final x = await lib.addQuote(
        QuoteDraft(
          text: text,
          workId: standalone ? null : (on ?? main).id,
          speaker: speaker,
          chapter: chapter,
          location: location,
          note: note,
          translation: translation,
          language: language,
          color: color,
          favorite: favorite,
          notedAt: at,
          tags: tags,
          boardId: board.isEmpty ? null : s.boards[board]!.id,
          audio: audio,
          kindFields: kind,
        ),
      );
      return s.quotes[key] = x;
    }

    await q('one-word', 'Yes.', location: '1');
    await q(
      'ten-thousand',
      tenThousand,
      location: 'xii',
      chapter: 'I',
      tags: const ['long'],
    );
    await q('fifty-lines', fiftyLines, location: '1,024', color: 'green');
    await q(
      'verse',
      verse,
      speaker: 'William Shakespeare',
      chapter: 'Sonnet 18',
      color: 'purple',
      favorite: true,
    );
    await q('emoji', onlyEmoji, color: 'pink', on: s.works['emoji']);
    await q(
      'arabic',
      arabicQuote,
      language: 'ar',
      on: s.works['arabic'],
      translation: 'Nations are their morals.',
    );
    await q(
      'hebrew',
      hebrewQuote,
      language: 'he',
      on: s.works['hebrew'],
      speaker: 'הלל הזקן',
    );
    await q(
      'bengali',
      bengaliQuote,
      language: 'bn',
      on: s.works['bengali'],
      speaker: 'হরিহর',
      chapter: 'প্রথম অধ্যায়',
    );
    await q('mixed', mixedQuote, color: 'blue');
    await q(
      'long-note',
      'A short quote with a very long note.',
      note: longNote,
      color: 'orange',
    );
    await q('no-page', 'A quote with no page, no chapter, nothing.');
    await q(
      'long-chapter',
      'A quote in a chapter with a long title.',
      chapter: longChapter,
      location: 'p. 99999',
    );
    await q(
      'audio-0',
      'A quote heard at the very start of the book.',
      audio: const QuoteAudio(start: 0, end: 4, itemId: 'li-1'),
      location: '0:00',
    );
    await q(
      'audio-end',
      'A quote heard at the very end of a very long book.',
      audio: const QuoteAudio(start: 359990, end: 359999, itemId: 'li-1'),
      location: '99:59:59',
    );
    await q(
      'forty-tags',
      'A quote wearing forty tags.',
      tags: fortyTags,
      color: 'green',
    );
    await q(
      'long-tags',
      'A quote wearing long and odd tags.',
      tags: [...longTags, ...caseTags],
    );
    await q(
      'favourite',
      'A favourite quote, kept on a board.',
      favorite: true,
      board: 'plain',
    );
    await q(
      'html',
      '<b>Not bold</b> & <script>alert(1)</script> — "quoted" \'single\' &amp; entity',
      color: 'pink',
    );
    await q(
      'markdown',
      '**Not bold**, _not italic_, `not code`, [not a link](https://example.com)\n- not a list\n> not a quote',
    );
    await q(
      'url',
      'See https://example.com/a/very/long/path/that/keeps/going?with=query&and=more for details, or www.example.org.',
    );
    await q('today', 'Saved today.', at: now, board: 'long');
    await q(
      'yesterday',
      'Saved yesterday.',
      at: now.subtract(const Duration(days: 1)),
      board: 'long',
    );
    await q('1970', 'Saved at the epoch.', at: DateTime.utc(1970, 1, 1));
    await q(
      'future',
      'Saved in the far future.',
      at: DateTime.utc(2999, 12, 31),
    );
    await q(
      'on-this-day',
      'Saved on this day, years ago.',
      at: DateTime(now.year - 5, now.month, now.day),
    );
    for (final c in quoteColorsCycle) {
      await q('colour-$c', 'A $c quote.', color: c, board: 'bn');
    }
    await q(
      'speaker-long',
      'Spoken by somebody with a very long name.',
      speaker: hundredCharName,
      on: s.works['film'],
    );
    await q('emoji-board', 'On the emoji board.', board: 'emoji');
    await q(
      'dracula',
      'Listen to them, the children of the night. What music they make!',
      on: s.works['dracula-1897'],
      speaker: 'Count Dracula',
      chapter: 'Chapter II',
      location: '22',
    );
    await q(
      'film',
      'A dialogue from a silent film, as an intertitle.',
      on: s.works['film'],
      speaker: 'Johnnie Gray',
      location: '00:42:17',
    );
    await q(
      'zero-width',
      'Invisible\u200bspaces\u200band\u00adsoft\u00adhyphens and  double  spaces .',
    );
    // standalone quotes, one of every kind
    for (final k in quoteKinds) {
      await q(
        'kind-${k.isEmpty ? 'none' : k}',
        'A standalone ${k.isEmpty ? 'unkinded' : k} with every field filled in.',
        standalone: true,
        speaker: k == 'proverb' ? '' : 'Rabindranath Tagore',
        chapter: 'At the opening of a very long occasion name',
        location: 'Kolkata, Bengal, British India',
        kind: KindFields(
          kind: k,
          occasionDate: '1913-11',
          occasionCirca: true,
          region: 'South Asia',
          recipient: 'C. F. Andrews',
          workTitle: 'Gitanjali',
          locator: 'No. 35',
          sourceAuthor: 'Rabindranath Tagore',
        ),
      );
    }
    await q(
      'standalone-bare',
      'A standalone quote with nothing else at all.',
      standalone: true,
    );
  });
  return s;
}

const quoteColorsCycle = [
  'yellow',
  'green',
  'blue',
  'pink',
  'orange',
  'purple',
];
