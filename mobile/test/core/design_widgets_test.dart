import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:microinvest_edu/core/money/money.dart';
import 'package:microinvest_edu/core/theme/app_colors.dart';
import 'package:microinvest_edu/core/theme/app_theme.dart';
import 'package:microinvest_edu/core/widgets/amount_text.dart';
import 'package:microinvest_edu/core/widgets/app_card.dart';
import 'package:microinvest_edu/core/widgets/lesson_node.dart';
import 'package:microinvest_edu/core/widgets/loading_view.dart';
import 'package:microinvest_edu/core/widgets/progress_ring.dart';
import 'package:microinvest_edu/core/widgets/streak_widgets.dart';

Future<void> pumpThemed(
  WidgetTester tester,
  Widget child, {
  Brightness brightness = Brightness.light,
  bool disableAnimations = false,
  double textScale = 1,
}) => tester.pumpWidget(
  MaterialApp(
    theme: buildTheme(brightness),
    home: MediaQuery(
      data: MediaQueryData(
        disableAnimations: disableAnimations,
        textScaler: TextScaler.linear(textScale),
      ),
      child: Scaffold(
        body: Padding(padding: const EdgeInsets.all(16), child: child),
      ),
    ),
  ),
);

void main() {
  setUpAll(() => initializeDateFormatting('ru'));

  testWidgets('тема: Manrope, зелёный primary, свои роли в extension', (
    tester,
  ) async {
    for (final b in Brightness.values) {
      final t = buildTheme(b);
      expect(t.textTheme.bodyLarge?.fontFamily, 'Manrope');
      expect(t.extension<AppColors>(), isNotNull);
      expect(t.colorScheme.brightness, b);
    }
    expect(
      buildTheme(Brightness.light).colorScheme.primary,
      AppColors.light.success,
    );
  });

  testWidgets('LessonNode: статус не только цветом, семантика, зона ≥ 48', (
    tester,
  ) async {
    var taps = 0;
    await pumpThemed(
      tester,
      Column(
        children: [
          LessonNode(
            key: const Key('n1'),
            state: LessonNodeState.passed,
            number: 1,
            semanticsLabel: 'Урок 1, Бюджет, пройден',
            onTap: () => taps++,
          ),
          const LessonNode(
            key: Key('n2'),
            state: LessonNodeState.available,
            number: 2,
            semanticsLabel: 'Урок 2, Подушка, доступен',
          ),
          const LessonNode(
            key: Key('n3'),
            state: LessonNodeState.locked,
            number: 3,
            semanticsLabel: 'Урок 3, Вклады, заблокирован',
          ),
        ],
      ),
    );
    expect(
      find.descendant(
        of: find.byKey(const Key('n1')),
        matching: find.byIcon(Icons.check_rounded),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byKey(const Key('n3')),
        matching: find.byIcon(Icons.lock_rounded),
      ),
      findsOneWidget,
    );
    expect(find.text('2'), findsOneWidget);
    expect(find.bySemanticsLabel('Урок 2, Подушка, доступен'), findsOneWidget);
    final size = tester.getSize(find.byKey(const Key('n1')));
    expect(size.width, greaterThanOrEqualTo(48));
    expect(size.height, greaterThanOrEqualTo(48));
    await tester.tap(find.byKey(const Key('n1')));
    expect(taps, 1);
    // Пульс конечный: pumpAndSettle завершается.
    await tester.pumpAndSettle();
  });

  testWidgets('LessonNode без анимаций — статичен', (tester) async {
    await pumpThemed(
      tester,
      const LessonNode(
        state: LessonNodeState.available,
        number: 4,
        semanticsLabel: 'Урок 4',
      ),
      disableAnimations: true,
    );
    expect(tester.hasRunningAnimations, isFalse);
  });

  testWidgets('ProgressRing: значение в семантике, без анимаций — сразу', (
    tester,
  ) async {
    final handle = tester.ensureSemantics();
    await pumpThemed(
      tester,
      const ProgressRing(value: 0.35, semanticsLabel: 'Прогресс курса'),
      disableAnimations: true,
    );
    expect(tester.hasRunningAnimations, isFalse);
    final node = tester.getSemantics(find.byType(ProgressRing));
    expect(node.label, 'Прогресс курса');
    expect(node.value, '35 %');
    handle.dispose();
  });

  testWidgets('StreakBadge и WeekStrip', (tester) async {
    await pumpThemed(
      tester,
      Column(
        children: [
          const StreakBadge(days: 4, large: true),
          WeekStrip(
            days: [
              for (var i = 0; i < 7; i++)
                (date: DateTime.utc(2026, 11, 6 + i), completed: i.isOdd),
            ],
          ),
        ],
      ),
    );
    expect(find.text('4'), findsOneWidget);
    expect(find.bySemanticsLabel('Серия занятий: 4'), findsOneWidget);
    expect(find.byIcon(Icons.check_rounded), findsNWidgets(3));
    expect(find.bySemanticsLabel('12 ноября: занятия не было'), findsOneWidget);
  });

  testWidgets('AmountText не переносится и не обрезается при 200 %', (
    tester,
  ) async {
    await pumpThemed(
      tester,
      SizedBox(
        width: 240,
        child: AmountText(
          Money.fromApi('9999999999.99'),
          semanticsPrefix: 'Виртуальный баланс',
        ),
      ),
      textScale: 2,
    );
    expect(tester.takeException(), isNull);
    final text = tester.widget<Text>(find.byType(Text));
    expect(text.maxLines, 1);
    expect(
      text.style?.fontFeatures,
      contains(const FontFeature.tabularFigures()),
    );
    expect(
      tester.getSize(find.byType(AmountText)).width,
      lessThanOrEqualTo(240),
    );
  });

  testWidgets('EmptyState, SectionHeader (header), EduBadge, AppCard', (
    tester,
  ) async {
    var tapped = false;
    await pumpThemed(
      tester,
      ListView(
        children: [
          const SectionHeader('Мои цели', subtitle: 'Учебные накопления'),
          const EduBadge(),
          AppCard(onTap: () => tapped = true, child: const Text('Карточка')),
          EmptyState(
            icon: Icons.flag_rounded,
            title: 'Целей пока нет',
            message: 'Создайте первую цель',
            action: FilledButton(
              onPressed: () {},
              child: const Text('Создать'),
            ),
          ),
        ],
      ),
    );
    expect(find.text('Учебный'), findsOneWidget);
    expect(find.text('Целей пока нет'), findsOneWidget);
    final header = tester.getSemantics(find.text('Мои цели'));
    expect(header.flagsCollection.isHeader, isTrue);
    await tester.tap(find.text('Карточка'));
    expect(tapped, isTrue);
  });

  testWidgets('LoadingView — skeleton без бесконечной анимации', (
    tester,
  ) async {
    await pumpThemed(tester, const LoadingView(label: 'Загружаем'));
    expect(find.byType(SkeletonBlock), findsWidgets);
    expect(find.byType(CircularProgressIndicator), findsNothing);
    await tester.pumpAndSettle();
  });

  testWidgets('SegmentedProgress: N сегментов', (tester) async {
    await pumpThemed(tester, const SegmentedProgress(total: 5, current: 2));
    expect(find.byType(AnimatedContainer), findsNWidgets(5));
    await tester.pumpAndSettle();
  });

  testWidgets('тёмная тема строит компоненты без ошибок', (tester) async {
    await pumpThemed(
      tester,
      const Column(
        children: [
          StreakBadge(days: 0),
          ProgressRing(value: 1, semanticsLabel: 'Готово'),
          EduBadge(),
        ],
      ),
      brightness: Brightness.dark,
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });
}
