import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/network/api_error.dart';
import '../../../core/providers.dart';
import '../../../core/theme/app_colors.dart';
import '../../../core/theme/tokens.dart';
import '../application/session.dart';
import '../application/validators.dart';
import '../data/auth_repository.dart';

enum AuthMode { login, register }

/// Экран входа или регистрации (E8): градиентная шапка с логотипом и преимуществами,
/// карточка формы поверх неё, иконки полей и индикатор надёжности пароля.
/// После успеха сессия сохраняется, переход выполняет redirect роутера (на `from` или `/home`).
class AuthFormScreen extends ConsumerStatefulWidget {
  const AuthFormScreen({super.key, required this.mode});

  final AuthMode mode;

  @override
  ConsumerState<AuthFormScreen> createState() => _AuthFormScreenState();
}

class _AuthFormScreenState extends ConsumerState<AuthFormScreen> {
  final _form = GlobalKey<FormState>();
  final _email = TextEditingController();
  final _password = TextEditingController();
  bool _submitting = false;
  bool _obscure = true;
  ApiError? _error;
  int _cooldown = 0; // секунды до разрешения повтора после 429
  Timer? _timer;

  bool get _isLogin => widget.mode == AuthMode.login;

  @override
  void initState() {
    super.initState();
    _password.addListener(() {
      if (!_isLogin) setState(() {}); // индикатор надёжности
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    _email.dispose();
    _password.dispose();
    super.dispose();
  }

  void _startCooldown(Duration d) {
    _timer?.cancel();
    setState(() => _cooldown = d.inSeconds.clamp(1, 3600));
    _timer = Timer.periodic(const Duration(seconds: 1), (t) {
      if (!mounted) return t.cancel();
      setState(() => _cooldown--);
      if (_cooldown <= 0) t.cancel();
    });
  }

  Future<void> _submit() async {
    if (_submitting || _cooldown > 0) return;
    setState(() => _error = null);
    if (!_form.currentState!.validate()) return;
    setState(() => _submitting = true);
    final repo = ref.read(authRepositoryProvider);
    final email = _email.text.trim();
    try {
      final AuthResult result = _isLogin
          ? await repo.login(email, _password.text)
          : await repo.register(email, _password.text);
      await ref.read(sessionProvider.notifier).signIn(result);
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _error = e);
      if (e.code == ApiErrorCode.rateLimited) {
        _startCooldown(e.retryAfter ?? const Duration(seconds: 60));
      }
      // Неуспешный вход не должен оставлять пароль в поле при 401.
      if (e.code == ApiErrorCode.unauthenticated) _password.clear();
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  String? _fieldError(String field) =>
      _error?.code == ApiErrorCode.validation && _error?.field == field
      ? _error!.userMessage
      : null;

  String _errorText(ApiError e) =>
      e.code == ApiErrorCode.rateLimited && _cooldown > 0
      ? 'Слишком много попыток, попробуйте через $_cooldown с'
      : e.userMessage;

  @override
  Widget build(BuildContext context) {
    final from = GoRouterState.of(context).uri.queryParameters['from'];
    final otherRoute = Uri(
      path: _isLogin ? '/register' : '/login',
      queryParameters: from == null ? null : {'from': from},
    ).toString();
    final showBanner =
        _error != null && _error!.code != ApiErrorCode.validation ||
        (_error?.code == ApiErrorCode.validation && _error?.field == null);
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;

    return Scaffold(
      body: SingleChildScrollView(
        child: Column(
          children: [
            _Hero(isLogin: _isLogin, onBack: () => context.go('/onboarding')),
            Center(
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 480),
                child: Transform.translate(
                  offset: const Offset(0, -36),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: Space.screen,
                    ),
                    child: _FormCard(
                      child: Form(
                        key: _form,
                        child: AutofillGroup(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              Semantics(
                                header: true,
                                child: Text(
                                  _isLogin ? 'Вход' : 'Регистрация',
                                  style: text.titleLarge,
                                ),
                              ),
                              const SizedBox(height: Space.xs),
                              Text(
                                _isLogin
                                    ? 'Введите email и пароль от аккаунта.'
                                    : 'Займёт меньше минуты.',
                                style: text.bodyMedium?.copyWith(
                                  color: scheme.onSurfaceVariant,
                                ),
                              ),
                              if (_isLogin &&
                                  ref
                                      .read(sessionProvider.notifier)
                                      .wasExpired) ...[
                                const SizedBox(height: Space.m),
                                const Text('Сессия истекла — войдите снова.'),
                              ],
                              const SizedBox(height: Space.l),
                              TextFormField(
                                key: const Key('email'),
                                controller: _email,
                                enabled: !_submitting,
                                keyboardType: TextInputType.emailAddress,
                                autofillHints: const [AutofillHints.email],
                                textInputAction: TextInputAction.next,
                                decoration: InputDecoration(
                                  labelText: 'Email',
                                  hintText: 'name@example.org',
                                  prefixIcon: const Icon(
                                    Icons.alternate_email_rounded,
                                  ),
                                  errorText: _fieldError('email'),
                                ),
                                validator: AuthValidators.email,
                              ),
                              const SizedBox(height: Space.m),
                              TextFormField(
                                key: const Key('password'),
                                controller: _password,
                                enabled: !_submitting,
                                obscureText: _obscure,
                                autofillHints: [
                                  _isLogin
                                      ? AutofillHints.password
                                      : AutofillHints.newPassword,
                                ],
                                textInputAction: TextInputAction.done,
                                onFieldSubmitted: (_) => _submit(),
                                decoration: InputDecoration(
                                  labelText: 'Пароль',
                                  helperText: _isLogin
                                      ? null
                                      : 'От 10 до 128 символов',
                                  prefixIcon: const Icon(
                                    Icons.lock_outline_rounded,
                                  ),
                                  errorText: _fieldError('password'),
                                  suffixIcon: IconButton(
                                    tooltip: _obscure
                                        ? 'Показать пароль'
                                        : 'Скрыть пароль',
                                    icon: Icon(
                                      _obscure
                                          ? Icons.visibility
                                          : Icons.visibility_off,
                                    ),
                                    onPressed: () =>
                                        setState(() => _obscure = !_obscure),
                                  ),
                                ),
                                validator: _isLogin
                                    ? AuthValidators.password
                                    : AuthValidators.newPassword,
                              ),
                              if (!_isLogin && _password.text.isNotEmpty) ...[
                                const SizedBox(height: Space.s),
                                PasswordStrength(_password.text),
                              ],
                              if (showBanner) ...[
                                const SizedBox(height: Space.l),
                                _ErrorBanner(_errorText(_error!)),
                              ],
                              const SizedBox(height: Space.xl),
                              FilledButton(
                                key: const Key('submit'),
                                onPressed: _submitting || _cooldown > 0
                                    ? null
                                    : _submit,
                                child: _submitting
                                    ? const SizedBox.square(
                                        dimension: 20,
                                        child: CircularProgressIndicator(
                                          strokeWidth: 2,
                                        ),
                                      )
                                    : Row(
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          Flexible(
                                            child: Text(
                                              _isLogin
                                                  ? 'Войти'
                                                  : 'Создать аккаунт',
                                              overflow: TextOverflow.ellipsis,
                                            ),
                                          ),
                                          const SizedBox(width: Space.s),
                                          const Icon(
                                            Icons.arrow_forward_rounded,
                                            size: 20,
                                          ),
                                        ],
                                      ),
                              ),
                              const SizedBox(height: Space.m),
                              Row(
                                children: [
                                  const Expanded(child: Divider()),
                                  Padding(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: Space.m,
                                    ),
                                    child: Text(
                                      'или',
                                      style: text.bodySmall?.copyWith(
                                        color: scheme.onSurfaceVariant,
                                      ),
                                    ),
                                  ),
                                  const Expanded(child: Divider()),
                                ],
                              ),
                              const SizedBox(height: Space.xs),
                              TextButton(
                                onPressed: _submitting
                                    ? null
                                    : () => context.go(otherRoute),
                                child: Text(
                                  _isLogin
                                      ? 'Нет аккаунта — зарегистрироваться'
                                      : 'Уже есть аккаунт — войти',
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(
                Space.xl,
                0,
                Space.xl,
                Space.xl,
              ),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Icon(
                    Icons.verified_user_outlined,
                    size: 16,
                    color: scheme.onSurfaceVariant,
                  ),
                  const SizedBox(width: Space.xs),
                  Flexible(
                    child: Text(
                      'Учебный симулятор: реальные деньги не используются',
                      style: text.bodySmall?.copyWith(
                        color: scheme.onSurfaceVariant,
                      ),
                      textAlign: TextAlign.center,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Градиентная шапка: «Назад», логотип, заголовок и преимущества.
class _Hero extends StatelessWidget {
  const _Hero({required this.isLogin, required this.onBack});

  final bool isLogin;
  final VoidCallback onBack;

  @override
  Widget build(BuildContext context) {
    final app = AppColors.of(context);
    final text = Theme.of(context).textTheme;
    final on = app.onBrand;
    return Container(
      width: double.infinity,
      decoration: BoxDecoration(
        gradient: app.brandGradient,
        borderRadius: const BorderRadius.vertical(bottom: Radius.circular(36)),
      ),
      child: Stack(
        children: [
          Positioned.fill(
            child: ExcludeSemantics(
              child: CustomPaint(painter: _GrowthPainter(on)),
            ),
          ),
          SafeArea(
            bottom: false,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(
                Space.s,
                Space.s,
                Space.screen,
                Space.xxl + 36,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  IconButton(
                    tooltip: 'Назад',
                    color: on,
                    icon: const Icon(Icons.arrow_back_rounded),
                    onPressed: onBack,
                  ),
                  Padding(
                    padding: const EdgeInsets.only(left: Space.m),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            const AppLogo(size: 44),
                            const SizedBox(width: Space.m),
                            Flexible(
                              child: Text(
                                'MicroInvest Edu',
                                overflow: TextOverflow.ellipsis,
                                style: text.titleMedium?.copyWith(color: on),
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: Space.l),
                        Text(
                          isLogin
                              ? 'С возвращением!'
                              : 'Пусть накопления работают',
                          style: text.headlineMedium?.copyWith(
                            color: on,
                            fontWeight: FontWeight.w800,
                            height: 1.15,
                          ),
                        ),
                        const SizedBox(height: Space.s),
                        Text(
                          isLogin
                              ? 'Ваши цели, портфель и курсы ждут.'
                              : 'Цели, подбор бумаг Мосбиржи под ваш срок и '
                                    'курсы по инвестициям — в одном приложении.',
                          style: text.bodyLarge?.copyWith(color: on),
                        ),
                        if (!isLogin) ...[
                          const SizedBox(height: Space.l),
                          const Wrap(
                            spacing: Space.s,
                            runSpacing: Space.s,
                            children: [
                              _Perk(Icons.pie_chart_rounded, 'Диверсификация'),
                              _Perk(Icons.school_rounded, '3 курса'),
                              _Perk(Icons.shield_rounded, 'Без риска'),
                            ],
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _Perk extends StatelessWidget {
  const _Perk(this.icon, this.label);

  final IconData icon;
  final String label;

  @override
  Widget build(BuildContext context) {
    final on = AppColors.of(context).onBrand;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.35),
        borderRadius: BorderRadius.circular(Radii.chip),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 16, color: on),
          const SizedBox(width: 6),
          Flexible(
            child: Text(
              label,
              style: Theme.of(context).textTheme.labelMedium
                  ?.copyWith(color: on, fontWeight: FontWeight.w700),
            ),
          ),
        ],
      ),
    );
  }
}

/// Логотип: тёмный квадрат со скруглением и растущим графиком.
class AppLogo extends StatelessWidget {
  const AppLogo({super.key, this.size = 48});

  final double size;

  @override
  Widget build(BuildContext context) {
    final app = AppColors.of(context);
    return ExcludeSemantics(
      child: Container(
        width: size,
        height: size,
        decoration: BoxDecoration(
          color: app.onBrand,
          borderRadius: BorderRadius.circular(size * 0.3),
        ),
        child: Icon(
          Icons.trending_up_rounded,
          color: app.brandEnd,
          size: size * 0.62,
        ),
      ),
    );
  }
}

/// Декор шапки: полупрозрачные круги и растущая линия графика.
class _GrowthPainter extends CustomPainter {
  _GrowthPainter(this.color);

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final fill = Paint()..color = color.withValues(alpha: 0.06);
    canvas
      ..drawCircle(Offset(size.width * 0.92, size.height * 0.12), 90, fill)
      ..drawCircle(Offset(size.width * 0.78, size.height * 0.95), 60, fill);
    final line = Paint()
      ..color = color.withValues(alpha: 0.14)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 4
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round;
    final w = size.width, h = size.height;
    final path = Path()
      ..moveTo(w * 0.40, h * 0.86)
      ..lineTo(w * 0.52, h * 0.70)
      ..lineTo(w * 0.62, h * 0.76)
      ..lineTo(w * 0.76, h * 0.50)
      ..lineTo(w * 0.86, h * 0.56)
      ..lineTo(w * 0.98, h * 0.30);
    canvas.drawPath(path, line);
  }

  @override
  bool shouldRepaint(_GrowthPainter old) => old.color != color;
}

class _FormCard extends StatelessWidget {
  const _FormCard({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.all(Space.xl),
      decoration: BoxDecoration(
        color: scheme.surfaceContainer,
        borderRadius: BorderRadius.circular(28),
        border: Border.all(color: scheme.outlineVariant),
        boxShadow: [
          BoxShadow(
            color: Colors.black.withValues(alpha: 0.08),
            blurRadius: 24,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: child,
    );
  }
}

class _ErrorBanner extends StatelessWidget {
  const _ErrorBanner(this.message);

  final String message;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.all(Space.m),
      decoration: BoxDecoration(
        color: scheme.errorContainer,
        borderRadius: BorderRadius.circular(Radii.field),
      ),
      child: Row(
        children: [
          Icon(Icons.error_outline_rounded, color: scheme.onErrorContainer),
          const SizedBox(width: Space.s),
          Expanded(
            child: Text(
              message,
              key: const Key('form-error'),
              style: TextStyle(color: scheme.onErrorContainer),
            ),
          ),
        ],
      ),
    );
  }
}

/// Индикатор надёжности пароля: 3 сегмента и подпись. Только подсказка —
/// правила проверки остаются в [AuthValidators] и на сервере.
class PasswordStrength extends StatelessWidget {
  const PasswordStrength(this.password, {super.key});

  final String password;

  /// 0 — слабый (короче 10), 1 — средний, 2 — хороший, 3 — надёжный.
  static int score(String p) {
    if (p.length < 10) return 0;
    var s = 1;
    final hasLetter = RegExp(r'[A-Za-zА-Яа-яЁё]').hasMatch(p);
    final hasDigit = RegExp(r'\d').hasMatch(p);
    final hasOther = RegExp(r'[^A-Za-zА-Яа-яЁё\d]').hasMatch(p);
    final hasCase =
        RegExp(r'[A-ZА-ЯЁ]').hasMatch(p) && RegExp(r'[a-zа-яё]').hasMatch(p);
    if (hasLetter && hasDigit) s++;
    if ((hasOther || hasCase) && p.length >= 12) s++;
    return s;
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final app = AppColors.of(context);
    final s = score(password);
    const labels = ['Слишком короткий', 'Средний', 'Хороший', 'Надёжный'];
    final colors = [scheme.error, app.accent, app.brandDeep, app.brand];
    return Semantics(
      label: 'Надёжность пароля: ${labels[s]}',
      excludeSemantics: true,
      child: Row(
        children: [
          for (var i = 0; i < 3; i++) ...[
            Expanded(
              child: AnimatedContainer(
                duration: Motion.medium,
                height: 6,
                decoration: BoxDecoration(
                  color: i < s || (s == 0 && i == 0)
                      ? colors[s]
                      : scheme.outlineVariant,
                  borderRadius: BorderRadius.circular(Radii.chip),
                ),
              ),
            ),
            if (i < 2) const SizedBox(width: 6),
          ],
          const SizedBox(width: Space.m),
          Text(
            labels[s],
            key: const Key('password-strength'),
            style: Theme.of(context).textTheme.labelMedium
                ?.copyWith(color: scheme.onSurfaceVariant),
          ),
        ],
      ),
    );
  }
}
