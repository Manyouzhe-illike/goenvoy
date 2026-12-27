/**
 * @name Request URL in an error message
 * @description An error built from the text of a request URL repeats any credential in that URL.
 * @kind problem
 * @problem.severity error
 * @precision high
 * @id go/request-url-in-later-error
 * @tags security
 *       external/cwe/cwe-209
 */

import UrlError

/** Holds if `call` builds an error from its arguments. */
predicate buildsError(DataFlow::CallNode call) {
  call.getTarget().hasQualifiedName("fmt", "Errorf") or
  call.getTarget().hasQualifiedName("errors", "New")
}

/** Holds if `url` becomes the request URL of `call`, directly or through a wrapper's parameter. */
predicate isRequestUrl(DataFlow::Node url, DataFlow::CallNode call) {
  isRequestConstructor(call, url)
  or
  exists(FuncDef f, int i, DataFlow::Node inner |
    call.getACallee() = f and
    url = call.getArgument(i) and
    isRequestUrl(inner, _) and
    DataFlow::localFlow(DataFlow::parameterNode(f.getParameter(i)), inner)
  )
}

/** Gets the text of the place that `node` reads from `base`: `c.authURL`, `u.String()`. */
string placeOf(DataFlow::Node node, ValueEntity base) {
  node = base.getARead() and result = "."
  or
  result = placeOf(node.(DataFlow::PointerDereferenceNode).getOperand(), base)
  or
  exists(DataFlow::FieldReadNode read | node = read |
    result = placeOf(read.getBase(), base) + read.getFieldName() + "."
  )
  or
  exists(DataFlow::MethodCallNode call | node = call |
    call.getTarget().hasQualifiedName("net/url", "URL", "String") and
    result = placeOf(call.getReceiver(), base) + "String()"
  )
}

/** Holds if `w` writes a field behind `base`. */
predicate writesBehind(IR::WriteInstruction w, ValueEntity base) {
  exists(Write write, DataFlow::Node written |
    write = w and
    write.writesFieldPreUpdate(written, _, _) and
    exists(placeOf(written, base))
  )
}

/** Holds if control can pass from `a` through a field write behind `base` to `b`. */
predicate writtenBetween(DataFlow::Node a, DataFlow::Node b, ValueEntity base) {
  exists(IR::WriteInstruction w |
    writesBehind(w, base) and
    exists(placeOf(a, base)) and
    exists(placeOf(b, base)) and
    a.asInstruction().getASuccessor+() = w and
    w.getASuccessor+() = b.asInstruction()
  )
}

/** Holds if `a` and `b` read the same field or URL text, and no field behind it is written between. */
predicate samePlace(DataFlow::Node a, DataFlow::Node b) {
  exists(ValueEntity base, string place |
    place = placeOf(a, base) and
    place = placeOf(b, base) and
    place != "." and
    not writtenBetween(a, b, base) and
    not writtenBetween(b, a, base)
  )
}

/** Holds if `node` holds the same text as the request URL `url`. */
predicate sameValue(DataFlow::Node node, DataFlow::Node url) {
  isRequestUrl(url, _) and
  (
    DataFlow::localFlow(node, url)
    or
    globalValueNumber(node) = globalValueNumber(url)
    or
    exists(DataFlow::Node read | DataFlow::localFlow(read, url) and samePlace(node, read))
  )
}

/** Holds if `pointer` is the parsed URL whose text is the request URL. */
predicate parsedUrl(DataFlow::Node pointer) {
  exists(DataFlow::MethodCallNode call, DataFlow::Node url |
    isRequestUrl(url, _) and
    DataFlow::localFlow(call, url) and
    call.getTarget().hasQualifiedName("net/url", "URL", "String")
  |
    DataFlow::localFlow(pointer, call.getReceiver())
    or
    samePlace(pointer, call.getReceiver())
  )
}

newtype TState =
  TRequest() or
  TParsed() or
  TText()

module UrlConfig implements DataFlow::StateConfigSig {
  class FlowState = TState;

  predicate isSource(DataFlow::Node node, FlowState state) {
    state = TText() and sameValue(node, _)
    or
    state = TParsed() and parsedUrl(node)
    or
    state = TRequest() and
    exists(DataFlow::CallNode call | isRequestConstructor(call, _) and node = call.getResult(0))
  }

  predicate isSink(DataFlow::Node node, FlowState state) {
    (state = TText() or state = TParsed()) and
    exists(DataFlow::CallNode call | buildsError(call) and node = call.getASyntacticArgument())
  }

  predicate isBarrier(DataFlow::Node node) {
    holdsNoText(node)
    or
    node.(DataFlow::FieldReadNode).getField().hasQualifiedName("net/url", "URL", ["Host", "Scheme"])
    or
    node.(DataFlow::MethodCallNode)
        .getTarget()
        .hasQualifiedName("net/url", "URL", ["Hostname", "Port"])
  }

  predicate isBarrier(DataFlow::Node node, FlowState state) {
    // Why: a request, a response and their errors belong to the other states and to the other query
    state = TText() and
    (
      node.getType().(PointerType).getBaseType().hasQualifiedName("net/http", _) or
      node.getType() = Builtin::error().getType()
    )
  }

  predicate isAdditionalFlowStep(
    DataFlow::Node pred, FlowState predState, DataFlow::Node succ, FlowState succState
  ) {
    predState = TText() and succState = TText() and textStep(pred, succ)
    or
    // Why: Redacted hides the password before the host only, not a key in the path or query
    predState = TParsed() and
    succState = TText() and
    exists(DataFlow::MethodCallNode call |
      call = succ and
      call.getTarget().hasQualifiedName("net/url", "URL", "Redacted") and
      pred = call.getReceiver()
    )
    or
    predState = TRequest() and succState = TRequest() and copiesRequest(succ, pred)
    or
    predState = TRequest() and
    succState = TText() and
    exists(DataFlow::FieldReadNode read |
      read = succ and
      read.getField().hasQualifiedName("net/http", "Request", "URL") and
      pred = read.getBase().(DataFlow::PointerDereferenceNode).getOperand()
    )
  }
}

module UrlFlow = DataFlow::GlobalWithState<UrlConfig>;

from DataFlow::Node sink
where UrlFlow::flow(_, sink)
select sink, "This error repeats the URL of a request."
