import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/network/api_error.dart';
import '../../../core/providers.dart';
import '../application/session.dart';
import '../application/validators.dart';
import '../data/auth_repository.dart';

enum AuthMode { login, register }

/// Экран входа или регистрации. После успеха сессия сохраняется, переход выполняет
/// redirect роутера (на `from` или `/home`).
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
    return Scaffold(
      appBar: AppBar(
        title: Text(_isLogin ? 'Вход' : 'Регистрация'),
        leading: BackButton(onPressed: () => context.go('/onboarding')),
      ),
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 480),
              child: Form(
                key: _form,
                child: AutofillGroup(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (_isLogin &&
                          ref.read(sessionProvider.notifier).wasExpired) ...[
                        const Text('Сессия истекла — войдите снова.'),
                        const SizedBox(height: 16),
                      ],
                      TextFormField(
                        key: const Key('email'),
                        controller: _email,
                        enabled: !_submitting,
                        keyboardType: TextInputType.emailAddress,
                        autofillHints: const [AutofillHints.email],
                        textInputAction: TextInputAction.next,
                        decoration: InputDecoration(
                          labelText: 'Email',
                          errorText: _fieldError('email'),
                        ),
                        validator: AuthValidators.email,
                      ),
                      const SizedBox(height: 16),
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
                          helperText: _isLogin ? null : 'От 10 до 128 символов',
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
                      if (showBanner) ...[
                        const SizedBox(height: 16),
                        Text(
                          _errorText(_error!),
                          key: const Key('form-error'),
                          style: TextStyle(
                            color: Theme.of(context).colorScheme.error,
                          ),
                        ),
                      ],
                      const SizedBox(height: 24),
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
                            : Text(_isLogin ? 'Войти' : 'Создать аккаунт'),
                      ),
                      const SizedBox(height: 8),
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
    );
  }
}
