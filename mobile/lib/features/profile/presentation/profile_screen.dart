import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/disclaimer_banner.dart';
import '../../../core/theme/theme_mode.dart';
import '../../../core/theme/tokens.dart';
import '../../../core/widgets/app_card.dart';
import '../../../core/widgets/streak_widgets.dart';
import '../../auth/application/session.dart';
import '../../streak/data/streak_repository.dart';

class ProfileScreen extends ConsumerWidget {
  const ProfileScreen({super.key});

  Future<void> _signOut(BuildContext context, WidgetRef ref) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (c) => AlertDialog(
        title: const Text('Выйти из аккаунта?'),
        content: const Text(
          'Токен будет удалён с этого устройства и перестанет здесь '
          'использоваться. Данные аккаунта на сервере сохранятся.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(c, false),
            child: const Text('Отмена'),
          ),
          FilledButton(
            key: const Key('confirm-logout'),
            onPressed: () => Navigator.pop(c, true),
            child: const Text('Выйти'),
          ),
        ],
      ),
    );
    if (ok != true) return;
    await ref.read(sessionProvider.notifier).signOut();
    if (context.mounted) context.go('/onboarding');
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final user = ref.watch(sessionProvider).value;
    final streak = ref.watch(streakProvider);
    final mode = ref.watch(themeModeProvider);
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(title: const Text('Профиль')),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(
          Space.screen,
          Space.xs,
          Space.screen,
          Space.xl,
        ),
        children: [
          AppCard(
            child: Row(
              children: [
                CircleAvatar(
                  radius: 28,
                  backgroundColor: scheme.primaryContainer,
                  child: Icon(
                    Icons.person_rounded,
                    size: 32,
                    color: scheme.onPrimaryContainer,
                  ),
                ),
                const SizedBox(width: Space.l),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Электронная почта', style: text.labelMedium),
                      Text(
                        user?.email ?? '—',
                        key: const Key('profile-email'),
                        style: text.titleMedium,
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          AppCard(
            padding: const EdgeInsets.symmetric(vertical: Space.s),
            child: Column(
              children: [
                ListTile(
                  leading: StreakBadge(days: streak.value?.current ?? 0),
                  title: const Text('Лучшая серия занятий'),
                  subtitle: Text(switch (streak) {
                    AsyncData(:final value) =>
                      '${daysLabel(value.longest)} · сейчас ${daysLabel(value.current)}',
                    AsyncError() => 'Недоступно',
                    _ => '…',
                  }, key: const Key('profile-streak')),
                ),
                ListTile(
                  leading: const Icon(Icons.schedule_rounded),
                  title: const Text('Часовой пояс'),
                  subtitle: Text(
                    streak.value?.timeZone ?? user?.timeZone ?? '—',
                    key: const Key('profile-time-zone'),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    Space.l,
                    0,
                    Space.l,
                    Space.s,
                  ),
                  child: Text(
                    'День серии засчитывается по этому поясу. Он берётся с '
                    'устройства и меняется не чаще раза в сутки.',
                    style: text.bodySmall,
                  ),
                ),
                const Divider(),
                ListTile(
                  leading: const Icon(Icons.emoji_events_rounded),
                  title: const Text('Достижения'),
                  trailing: const Icon(Icons.chevron_right_rounded),
                  onTap: () => context.push('/achievements'),
                ),
              ],
            ),
          ),
          AppCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text('Тема оформления', style: text.titleMedium),
                const SizedBox(height: Space.m),
                SegmentedButton<ThemeMode>(
                  key: const Key('theme-mode'),
                  showSelectedIcon: false,
                  segments: const [
                    ButtonSegment(
                      value: ThemeMode.system,
                      icon: Icon(Icons.brightness_auto_rounded),
                      label: Text('Системная'),
                    ),
                    ButtonSegment(
                      value: ThemeMode.light,
                      icon: Icon(Icons.light_mode_rounded),
                      label: Text('Светлая'),
                    ),
                    ButtonSegment(
                      value: ThemeMode.dark,
                      icon: Icon(Icons.dark_mode_rounded),
                      label: Text('Тёмная'),
                    ),
                  ],
                  selected: {mode},
                  onSelectionChanged: (s) =>
                      ref.read(themeModeProvider.notifier).set(s.first),
                ),
                const SizedBox(height: Space.s),
                Text(
                  'Выбор хранится только на этом устройстве.',
                  style: text.bodySmall,
                ),
              ],
            ),
          ),
          const SizedBox(height: Space.s),
          const DisclaimerBanner(Disclaimers.virtualMoney),
          const SizedBox(height: Space.xl),
          OutlinedButton.icon(
            key: const Key('logout'),
            icon: const Icon(Icons.logout_rounded),
            label: const Text('Выйти'),
            onPressed: () => _signOut(context, ref),
          ),
          const SizedBox(height: Space.s),
          Text(
            'Выход локальный: токен перестанет использоваться на этом устройстве.',
            style: text.bodySmall,
          ),
        ],
      ),
    );
  }
}
