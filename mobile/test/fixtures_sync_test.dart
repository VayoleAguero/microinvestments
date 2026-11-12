import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

import '../integration_test/fixtures/learning_answers.dart';

/// Fixture правильных ответов интеграционного теста должен совпадать с seed.
void main() {
  test('learning_answers.dart синхронизирован с db/seeds/001_learning.sql', () {
    final sql = File('../db/seeds/001_learning.sql').readAsStringSync();

    // quiz_questions: ('<question_id>', '<module_id>', ...
    final questionModule = {
      for (final m in RegExp(
        r"\('(20000000-[0-9a-f-]+)',\s*'(10000000-[0-9a-f-]+)'",
      ).allMatches(sql))
        m.group(1)!: m.group(2)!,
    };
    // quiz_options: ('<option_id>', '<question_id>', '<label>', true|false, ...
    final correct = <String, Map<String, String>>{};
    for (final m in RegExp(
      r"\('(30000000-[0-9a-f-]+)',\s*'(20000000-[0-9a-f-]+)',\s*'[^']*',\s*true",
    ).allMatches(sql)) {
      final question = m.group(2)!;
      final module = questionModule[question]!;
      final byQuestion = correct.putIfAbsent(module, () => {});
      expect(byQuestion.containsKey(question), isFalse, reason: 'один верный');
      byQuestion[question] = m.group(1)!;
    }

    expect(correct, hasLength(17));
    expect(learningModules, correct);
  });
}
