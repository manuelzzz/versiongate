import 'package:flutter/material.dart';

import 'versiongate_client.dart';

void main() {
  runApp(const VersionGateExampleApp());
}

class VersionGateExampleApp extends StatelessWidget {
  const VersionGateExampleApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'VersionGate Flutter Example',
      theme: ThemeData(
        colorSchemeSeed: Colors.indigo,
        useMaterial3: true,
      ),
      home: const UpdateCheckDemoPage(),
    );
  }
}

class UpdateCheckDemoPage extends StatefulWidget {
  const UpdateCheckDemoPage({super.key});

  @override
  State<UpdateCheckDemoPage> createState() => _UpdateCheckDemoPageState();
}

class _UpdateCheckDemoPageState extends State<UpdateCheckDemoPage> {
  final _baseUrlController = TextEditingController(text: 'http://localhost:8888');
  final _appIdController = TextEditingController(text: 'acme-ios');
  final _versionController = TextEditingController(text: '1.0.0');

  bool _loading = false;
  UpdateCheckResult? _result;
  String? _error;

  @override
  void dispose() {
    _baseUrlController.dispose();
    _appIdController.dispose();
    _versionController.dispose();
    super.dispose();
  }

  Future<void> _checkVersion(String version) async {
    _versionController.text = version;
    setState(() {
      _loading = true;
      _error = null;
      _result = null;
    });

    final client = VersionGateClient(baseUrl: _baseUrlController.text.trim());
    try {
      final result = await client.checkUpdate(
        applicationIdentifier: _appIdController.text.trim(),
        version: version.trim(),
      );
      if (!mounted) return;
      setState(() => _result = result);

      switch (result.action) {
        case UpdateAction.continueNormal:
          // Nothing to do — user can continue normally.
          break;
        case UpdateAction.optional:
          await _showOptionalUpdateDialog(result.latestRelease);
        case UpdateAction.required:
          await _showRequiredUpdateDialog(result.latestRelease);
      }
    } on VersionGateException catch (e) {
      if (!mounted) return;
      setState(() => _error = '${e.code} (HTTP ${e.statusCode}): ${e.message}');
    } catch (e) {
      if (!mounted) return;
      // Production apps should usually fail-open on network errors/timeouts
      // so offline users are not locked out of the app.
      setState(() => _error = 'Network error (fail-open in production): $e');
    } finally {
      client.close();
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  Future<void> _showOptionalUpdateDialog(LatestRelease? latest) {
    final versionLabel = latest != null ? 'v${latest.version}' : 'a new version';
    return showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Update available'),
        content: Text(
          'Version $versionLabel is available. You can update now or continue using the app.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Later'),
          ),
          FilledButton(
            onPressed: () {
              Navigator.of(context).pop();
              _showStoreRedirectSnackBar(latest);
            },
            child: const Text('Update'),
          ),
        ],
      ),
    );
  }

  Future<void> _showRequiredUpdateDialog(LatestRelease? latest) {
    final versionLabel = latest != null ? 'v${latest.version}' : 'the latest version';
    return showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (context) => PopScope(
        canPop: false,
        child: AlertDialog(
          title: const Text('Update required'),
          content: Text(
            'Please update to $versionLabel to continue using the app.',
          ),
          actions: [
            // Demo-only escape hatch so evaluators can switch scenarios
            // without restarting the app. Omit this in production.
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: const Text('Dismiss (demo only)'),
            ),
            FilledButton(
              onPressed: () => _showStoreRedirectSnackBar(latest),
              child: const Text('Update now'),
            ),
          ],
        ),
      ),
    );
  }

  void _showStoreRedirectSnackBar(LatestRelease? latest) {
    final target = latest != null ? 'v${latest.version}' : 'store';
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text('Open App Store / Play Store for $target')),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('VersionGate Update Check')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            controller: _baseUrlController,
            decoration: const InputDecoration(
              labelText: 'Base URL',
              helperText: 'Use http://10.0.2.2:8888 on Android emulator',
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _appIdController,
            decoration: const InputDecoration(
              labelText: 'Application Identifier',
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _versionController,
            decoration: const InputDecoration(
              labelText: 'Client Version (MAJOR.MINOR.PATCH)',
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed:
                _loading ? null : () => _checkVersion(_versionController.text),
            child: _loading
                ? const SizedBox(
                    height: 18,
                    width: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Text('Check for updates'),
          ),
          const SizedBox(height: 16),
          const Text(
            'Quick presets (against seeded acme-ios releases):',
            style: TextStyle(fontWeight: FontWeight.w600),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              OutlinedButton(
                onPressed: _loading ? null : () => _checkVersion('1.3.0'),
                child: const Text('1.3.0 (continue)'),
              ),
              OutlinedButton(
                onPressed: _loading ? null : () => _checkVersion('1.2.0'),
                child: const Text('1.2.0 (optional)'),
              ),
              OutlinedButton(
                onPressed: _loading ? null : () => _checkVersion('1.0.0'),
                child: const Text('1.0.0 (required)'),
              ),
            ],
          ),
          const SizedBox(height: 20),
          if (_result != null) _ResultCard(result: _result!),
          if (_error != null) _ErrorCard(message: _error!),
        ],
      ),
    );
  }
}

class _ResultCard extends StatelessWidget {
  const _ResultCard({required this.result});

  final UpdateCheckResult result;

  @override
  Widget build(BuildContext context) {
    final isContinue = result.action == UpdateAction.continueNormal;
    final color = isContinue ? Colors.green : Colors.orange;
    final latest = result.latestRelease;

    return Card(
      color: color.withValues(alpha: 0.1),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Action: ${result.action.wireValue}',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            if (isContinue)
              const Padding(
                padding: EdgeInsets.only(top: 4),
                child: Text('Up to date — continue normally.'),
              ),
            if (latest != null)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  'Latest release: ${latest.version} (build ${latest.buildNumber})',
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _ErrorCard extends StatelessWidget {
  const _ErrorCard({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Card(
      color: Theme.of(context).colorScheme.errorContainer,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Text(
          message,
          style: TextStyle(
            color: Theme.of(context).colorScheme.onErrorContainer,
          ),
        ),
      ),
    );
  }
}
