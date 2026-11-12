import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/disclaimer_banner.dart';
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
    return Scaffold(
      appBar: AppBar(title: const Text('Профиль')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.account_circle_outlined),
            title: const Text('Электронная почта'),
            subtitle: Text(user?.email ?? '—', key: const Key('profile-email')),
          ),
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.local_fire_department_outlined),
            title: const Text('Лучшая серия занятий'),
            subtitle: Text(switch (streak) {
              AsyncData(:final value) =>
                '${daysLabel(value.longest)} · сейчас ${daysLabel(value.current)}',
              AsyncError() => 'Недоступно',
              _ => '…',
            }, key: const Key('profile-streak')),
          ),
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.schedule_outlined),
            title: const Text('Часовой пояс'),
            subtitle: Text(
              streak.value?.timeZone ?? user?.timeZone ?? '—',
              key: const Key('profile-time-zone'),
            ),
          ),
          Text(
            'День серии засчитывается по этому поясу. Он берётся с устройства '
            'и меняется не чаще раза в сутки.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.emoji_events_outlined),
            title: const Text('Достижения'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push('/achievements'),
          ),
          const SizedBox(height: 16),
          const DisclaimerBanner(Disclaimers.virtualMoney),
          const SizedBox(height: 24),
          OutlinedButton.icon(
            key: const Key('logout'),
            icon: const Icon(Icons.logout),
            label: const Text('Выйти'),
            onPressed: () => _signOut(context, ref),
          ),
          const SizedBox(height: 8),
          Text(
            'Выход локальный: токен перестанет использоваться на этом устройстве.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ),
    );
  }
}
