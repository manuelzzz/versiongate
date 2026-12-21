import React, { useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  Modal,
  Pressable,
  SafeAreaView,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';

import {
  checkUpdate,
  UpdateCheckResponse,
  VersionGateError,
} from './src/versiongate';

export default function App() {
  const [baseUrl, setBaseUrl] = useState('http://localhost:8888');
  const [appIdentifier, setAppIdentifier] = useState('acme-ios');
  const [version, setVersion] = useState('1.0.0');

  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<UpdateCheckResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [requiredModalVisible, setRequiredModalVisible] = useState(false);

  async function runCheck(targetVersion: string) {
    setVersion(targetVersion);
    setLoading(true);
    setResult(null);
    setError(null);

    try {
      const data = await checkUpdate({
        baseUrl: baseUrl.trim(),
        applicationIdentifier: appIdentifier.trim(),
        version: targetVersion.trim(),
      });
      setResult(data);

      const latestVersion = data.latest_release?.version;
      switch (data.action) {
        case 'continue':
          // Nothing to do — user can continue normally.
          break;
        case 'optional':
          Alert.alert(
            'Update available',
            `Version ${latestVersion ?? 'new'} is available. You can update now or continue using the app.`,
            [
              { text: 'Later', style: 'cancel' },
              {
                text: 'Update',
                onPress: () =>
                  Alert.alert('Store redirect', `Open store for v${latestVersion ?? ''}`),
              },
            ],
          );
          break;
        case 'required':
          setRequiredModalVisible(true);
          break;
      }
    } catch (err) {
      if (err instanceof VersionGateError) {
        setError(`${err.code} (HTTP ${err.status}): ${err.message}`);
      } else {
        // Production apps should usually fail-open on network errors/timeouts
        // so offline users are not locked out of the app.
        setError(
          `Network error (fail-open in production): ${
            err instanceof Error ? err.message : String(err)
          }`,
        );
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <SafeAreaView style={styles.safeArea}>
      <ScrollView contentContainerStyle={styles.container}>
        <Text style={styles.title}>VersionGate Update Check</Text>

        <Text style={styles.label}>Base URL</Text>
        <TextInput
          style={styles.input}
          value={baseUrl}
          onChangeText={setBaseUrl}
          autoCapitalize="none"
          autoCorrect={false}
        />
        <Text style={styles.helper}>
          Use http://10.0.2.2:8888 on Android emulator
        </Text>

        <Text style={styles.label}>Application Identifier</Text>
        <TextInput
          style={styles.input}
          value={appIdentifier}
          onChangeText={setAppIdentifier}
          autoCapitalize="none"
          autoCorrect={false}
        />

        <Text style={styles.label}>Client Version (MAJOR.MINOR.PATCH)</Text>
        <TextInput
          style={styles.input}
          value={version}
          onChangeText={setVersion}
          autoCapitalize="none"
          autoCorrect={false}
        />

        <Pressable
          style={[styles.primaryButton, loading && styles.disabledButton]}
          disabled={loading}
          onPress={() => runCheck(version)}
        >
          {loading ? (
            <ActivityIndicator color="#ffffff" />
          ) : (
            <Text style={styles.primaryButtonText}>Check for updates</Text>
          )}
        </Pressable>

        <Text style={styles.sectionTitle}>
          Quick presets (against seeded acme-ios releases):
        </Text>
        <View style={styles.presetRow}>
          <Pressable
            style={styles.presetButton}
            disabled={loading}
            onPress={() => runCheck('1.3.0')}
          >
            <Text style={styles.presetText}>1.3.0 (continue)</Text>
          </Pressable>
          <Pressable
            style={styles.presetButton}
            disabled={loading}
            onPress={() => runCheck('1.2.0')}
          >
            <Text style={styles.presetText}>1.2.0 (optional)</Text>
          </Pressable>
          <Pressable
            style={styles.presetButton}
            disabled={loading}
            onPress={() => runCheck('1.0.0')}
          >
            <Text style={styles.presetText}>1.0.0 (required)</Text>
          </Pressable>
        </View>

        {result && (
          <View
            style={[
              styles.card,
              result.action === 'continue' ? styles.okCard : styles.warnCard,
            ]}
          >
            <Text style={styles.cardTitle}>Action: {result.action}</Text>
            {result.action === 'continue' && (
              <Text style={styles.cardBody}>
                Up to date — continue normally.
              </Text>
            )}
            {result.latest_release && (
              <Text style={styles.cardBody}>
                Latest release: {result.latest_release.version} (build{' '}
                {result.latest_release.build_number})
              </Text>
            )}
          </View>
        )}

        {error && (
          <View style={[styles.card, styles.errorCard]}>
            <Text style={styles.errorText}>{error}</Text>
          </View>
        )}
      </ScrollView>

      <Modal
        visible={requiredModalVisible}
        animationType="fade"
        transparent={false}
        onRequestClose={() => {
          // Intentionally empty: block Android hardware back button.
        }}
      >
        <SafeAreaView style={styles.modalContainer}>
          <Text style={styles.modalTitle}>Update required</Text>
          <Text style={styles.modalBody}>
            Please update to v{result?.latest_release?.version ?? 'latest'} to
            continue using the app.
          </Text>
          <Pressable
            style={styles.primaryButton}
            onPress={() =>
              Alert.alert(
                'Store redirect',
                `Open store for v${result?.latest_release?.version ?? ''}`,
              )
            }
          >
            <Text style={styles.primaryButtonText}>Update now</Text>
          </Pressable>

          {/* Demo-only escape hatch so evaluators can switch scenarios without restarting. */}
          <Pressable
            style={styles.demoDismiss}
            onPress={() => setRequiredModalVisible(false)}
          >
            <Text style={styles.demoDismissText}>Dismiss (demo only)</Text>
          </Pressable>
        </SafeAreaView>
      </Modal>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: { flex: 1, backgroundColor: '#ffffff' },
  container: { padding: 16, gap: 10 },
  title: { fontSize: 22, fontWeight: '700', marginBottom: 8 },
  label: { fontSize: 13, fontWeight: '600', color: '#374151' },
  helper: { fontSize: 12, color: '#6b7280', marginTop: -6, marginBottom: 4 },
  input: {
    borderWidth: 1,
    borderColor: '#d1d5db',
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 15,
  },
  primaryButton: {
    backgroundColor: '#4f46e5',
    borderRadius: 8,
    paddingVertical: 12,
    alignItems: 'center',
    marginTop: 6,
  },
  disabledButton: { opacity: 0.6 },
  primaryButtonText: { color: '#ffffff', fontWeight: '600', fontSize: 15 },
  sectionTitle: { fontSize: 14, fontWeight: '600', marginTop: 12 },
  presetRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
  presetButton: {
    borderWidth: 1,
    borderColor: '#6366f1',
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 8,
  },
  presetText: { color: '#4f46e5', fontWeight: '500' },
  card: { borderRadius: 8, padding: 14, marginTop: 12, gap: 4 },
  okCard: { backgroundColor: '#ecfdf5' },
  warnCard: { backgroundColor: '#fff7ed' },
  errorCard: { backgroundColor: '#fef2f2' },
  cardTitle: { fontSize: 16, fontWeight: '700' },
  cardBody: { fontSize: 14, color: '#1f2937' },
  errorText: { fontSize: 14, color: '#991b1b' },
  modalContainer: {
    flex: 1,
    justifyContent: 'center',
    padding: 24,
    gap: 16,
    backgroundColor: '#ffffff',
  },
  modalTitle: { fontSize: 24, fontWeight: '700' },
  modalBody: { fontSize: 16, color: '#374151', lineHeight: 22 },
  demoDismiss: { alignItems: 'center', paddingVertical: 8 },
  demoDismissText: { color: '#6b7280', fontSize: 13 },
});
