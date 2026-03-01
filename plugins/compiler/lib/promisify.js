/**
 * promisify()
 * Transforms callback-based function -- func(arg1, arg2 .. argN, callback) --
 * into an ES6-compatible Promise. Promisify provides a default callback of the
 * form (error, result) and rejects when `error` is truthy.
 *
 * @param {function} original - The function to promisify
 * @return {function} A promisified version of `original`
 */
function promisify(original) {
    // Ensure the argument is a function
    if (typeof original !== "function") {
        throw new TypeError("Argument to promisify must be a function");
    }

    return function () {
        var _this = this;

        for (var _len = arguments.length, args = new Array(_len), _key = 0; _key < _len; _key++) {
            args[_key] = arguments[_key];
        }

        return new Promise(function (resolve, reject) {
            var cb = args[args.length - 1];

            if (typeof cb === 'function') {
                original.apply(_this, args);
                return;
            } // Append the callback bound to the context


            args.push(function callback(err) {
                if (err) {
                    return reject(err);
                }

                if ((arguments.length <= 1 ? 0 : arguments.length - 1) === 1) {
                    return resolve(arguments.length <= 1 ? undefined : arguments[1]);
                }

                resolve();
            }); // Call the function.

            original.apply(_this, args);
        });
    };
}