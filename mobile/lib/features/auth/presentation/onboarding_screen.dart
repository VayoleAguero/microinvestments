import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../core/widgets/disclaimer_banner.dart';

class OnboardingScreen extends StatelessWidget {
  const OnboardingScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 480),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Icon(
                    Icons.school_outlined,
                    size: 64,
                    color: Theme.of(context).colorScheme.primary,
                  ),
                  const SizedBox(height: 16),
                  Text(
                    'MicroInvest Edu',
                    style: text.headlineMedium,
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: 8),
                  Text(
                    'Учитесь планировать накопления: ставьте цели, делайте '
                    'виртуальные взносы, смотрите расчётные сценарии и проходите '
                    'короткие уроки.',
                    style: text.bodyLarge,
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: 24),
                  const DisclaimerBanner(Disclaimers.onboarding),
                  const SizedBox(height: 24),
                  FilledButton(
                    onPressed: () => context.go('/register'),
                    child: const Text('Продолжить'),
                  ),
                  const SizedBox(height: 8),
                  TextButton(
                    onPressed: () => context.go('/login'),
                    child: const Text('Уже есть аккаунт — войти'),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
