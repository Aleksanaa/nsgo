// The library that nsgo build puts among the frameworks of iOS apps whose nsgo.yaml sets ios.declared_age_range: internal/platform/apple calls it through purego to reach Apple's DeclaredAgeRange framework (iOS 26+), whose AgeRangeService has no Objective-C interface. It only carries requests and answers across as JSON; the service's logic stays in Go.

import Foundation
#if canImport(UIKit)
import UIKit
#endif
#if os(iOS) && canImport(DeclaredAgeRange)
import DeclaredAgeRange
#endif

/// Answer hears each answer: the call's ID and the answer's JSON.
public typealias NsgoAgeRangeAnswer = @convention(c) (UInt32, UnsafePointer<UInt8>?, Int) -> Void

private let lock = NSLock()
private var answer: NsgoAgeRangeAnswer?

/// locked runs fn holding lock, as NSLocking's withLock does from iOS 16.
private func locked<T>(_ fn: () throws -> T) rethrows -> T {
    lock.lock()
    defer { lock.unlock() }
    return try fn()
}

private struct Request: Decodable {
    var gates: [Int]?
    var presentation: UInt64?
}

private struct Answer: Encodable {
    var error: String?
    var message: String?
    var lower: Int?
    var upper: Int?
    var declared: String?
    var declined: Bool?
}

private struct Failure: Error {
    var code: String
    var message: String?
}

private func presentationObject(_ raw: UInt64?) -> AnyObject? {
    guard let raw, raw != 0, let pointer = UnsafeRawPointer(bitPattern: UInt(raw)) else { return nil }
    return Unmanaged<AnyObject>.fromOpaque(pointer).takeUnretainedValue()
}

/// nsgo_agerange_start keeps fn, which hears every answer.
@_cdecl("nsgo_agerange_start")
public func nsgoAgeRangeStart(_ fn: NsgoAgeRangeAnswer) {
    locked { answer = fn }
}

/// nsgo_agerange_call carries out request, a JSON request, and answers call id once.
@_cdecl("nsgo_agerange_call")
public func nsgoAgeRangeCall(_ id: UInt32, _ request: UnsafePointer<CChar>) {
    let data = Data(String(cString: request).utf8)
    let decoded = Result { try JSONDecoder().decode(Request.self, from: data) }
    // Retain the caller's view controller or window scene synchronously while the caller still holds it, before crossing into the async Task.
    let presentation: AnyObject? = (try? decoded.get()).flatMap { presentationObject($0.presentation) }
    Task {
        var out = Answer()
        do {
            out = try await handle(try decoded.get(), presentation: presentation)
        } catch let f as Failure {
            out.error = f.code
            out.message = f.message
        } catch {
            out = mapError(error)
        }
        send(id, out)
    }
}

private func mapError(_ error: Error) -> Answer {
#if os(iOS) && canImport(DeclaredAgeRange)
    if #available(iOS 26.0, *), let e = error as? AgeRangeService.Error {
        switch e {
        case .notAvailable:
            return Answer(error: "unsupported", message: e.localizedDescription)
        case .invalidRequest:
            return Answer(error: "invalidRequest", message: e.localizedDescription)
        default:
            return Answer(error: "failed", message: e.localizedDescription)
        }
    }
#endif
    return Answer(error: "failed", message: String(describing: error))
}

#if os(iOS)
@MainActor
private func presentingViewController(from presentation: AnyObject?) -> UIViewController? {
    var top: UIViewController?
    if let vc = presentation as? UIViewController {
        top = vc
    } else if let scene = presentation as? UIWindowScene {
        let keyWindow = scene.windows.first(where: { $0.isKeyWindow }) ?? scene.windows.first
        top = keyWindow?.rootViewController
    }
    while let presented = top?.presentedViewController {
        top = presented
    }
    return top
}
#endif

private func handle(_ r: Request, presentation: AnyObject?) async throws -> Answer {
#if os(iOS) && canImport(DeclaredAgeRange)
    guard #available(iOS 26.0, *) else {
        throw Failure(code: "unsupported", message: "Declared Age Range requires iOS 26 or later")
    }
    let gates = r.gates ?? []
    guard gates.count >= 1 && gates.count <= 3 else {
        throw Failure(code: "invalidRequest", message: "Declared Age Range requires 1 to 3 age gates")
    }
    guard let vc = await presentingViewController(from: presentation) else {
        throw Failure(code: "failed", message: "no active view controller")
    }
    let response: AgeRangeService.Response
    switch gates.count {
    case 1:
        response = try await AgeRangeService.shared.requestAgeRange(ageGates: gates[0], in: vc)
    case 2:
        response = try await AgeRangeService.shared.requestAgeRange(ageGates: gates[0], gates[1], in: vc)
    default:
        response = try await AgeRangeService.shared.requestAgeRange(ageGates: gates[0], gates[1], gates[2], in: vc)
    }
    switch response {
    case .declinedSharing:
        return Answer(declined: true)
    case .sharing(let range):
        return Answer(
            lower: range.lowerBound ?? 0,
            upper: range.upperBound ?? 0,
            declared: declarationName(range.ageRangeDeclaration)
        )
    @unknown default:
        throw Failure(code: "failed", message: "unexpected Declared Age Range response")
    }
#else
    throw Failure(code: "unsupported", message: "Declared Age Range requires iOS 26 or later")
#endif
}

#if os(iOS) && canImport(DeclaredAgeRange)
@available(iOS 26.0, *)
private func declarationName(_ d: AgeRangeService.AgeRangeDeclaration?) -> String {
    guard let d else { return "unknown" }
    switch d {
    case .selfDeclared:
        return "selfDeclared"
    case .guardianDeclared:
        return "guardianDeclared"
    default:
        if #available(iOS 26.5, *), d == .confirmed {
            return "verified"
        }
        if #available(iOS 26.2, *) {
            // Earlier iOS 26.2..26.4 verification cases were unified under .confirmed in iOS 26.5.
            switch d {
            case .checkedByOtherMethod, .guardianCheckedByOtherMethod,
                 .governmentIDChecked, .guardianGovernmentIDChecked,
                 .paymentChecked, .guardianPaymentChecked:
                return "verified"
            default:
                break
            }
        }
        return "unknown"
    }
}
#endif

/// send answers call id with a.
private func send(_ id: UInt32, _ a: Answer) {
    guard let fn = locked({ answer }), let data = try? JSONEncoder().encode(a) else {
        return
    }
    data.withUnsafeBytes { fn(id, $0.bindMemory(to: UInt8.self).baseAddress, $0.count) }
}
